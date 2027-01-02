// Package engine owns the draft and running configurations and moves the
// system between them. A change is live only provisionally until the admin
// confirms it: with no confirmation the previous config comes back, and only
// confirmed configs are written to disk, so a reboot is also a rollback.
package engine

import (
	"aisense/internal/blocklist"
	"aisense/internal/geoip"
	"aisense/internal/password"
	"aisense/internal/pppoe"
	"aisense/internal/rescue"
	"aisense/internal/secret"
	"aisense/internal/sshd"
	"aisense/internal/sysinfo"
	"aisense/internal/trace"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"aisense/internal/compile"
	"aisense/internal/config"
	"aisense/internal/deps"
	"aisense/internal/nic"
	"aisense/internal/snapshot"
	"aisense/internal/wg"
)

type Paths struct {
	Config, State, Dnsmasq, Netplan, PPPoE, Resolved string
	Networkd                                         string // directory; "" leaves it alone
	WiFi                                             string // directory in memory
	SSH                                              string // directory; "" leaves it alone
	DNSBlock                                         string // file of blocked names; "" blocks none
	Chrony, Localtime                                string // of the clock; "" leaves it alone
	Journald                                         string // file for how long logs are kept; "" leaves it alone
	DNSQuiet                                         string // unit settings of dnsmasq; "" leaves them alone
	DNSJournal                                       string // settings of the part of the journal dnsmasq writes to
	AptAuto                                          string // settings of Ubuntu's own updates; "" leaves them alone
}

func DefaultPaths() Paths {
	return Paths{"/etc/aisense/config.json", "/var/lib/aisense", "/etc/dnsmasq.d/aisense.conf", "/etc/netplan/90-aisense.yaml", "/etc/aisense/pppoe.json", "/etc/systemd/resolved.conf.d/aisense.conf", "/etc/systemd/network", "/run/aisense-wifi", "/etc/ssh", "/var/lib/aisense-dns/block.servers", "/etc/chrony", "/etc/localtime", "/etc/systemd/journald.conf.d/aisense.conf", "/run/systemd/system/dnsmasq.service.d/aisense.conf", "/run/systemd/journald@dnsmasq.conf.d/aisense.conf", "/etc/apt/apt.conf.d/52aisense-unattended"}
}

func (p Paths) draft() string   { return filepath.Join(p.State, "draft.json") }
func (p Paths) Ruleset() string { return filepath.Join(p.State, "ruleset.nft") }
func (p Paths) history() string { return filepath.Join(p.State, "history") }

// Runner executes a system command; tests replace it.
type Runner func(stdin string, name string, args ...string) error

func Exec(stdin string, name string, args ...string) error {
	return ExecFor(45*time.Second, stdin, name, args...)
}

// ExecFor is Exec with another time limit.
func ExecFor(limit time.Duration, stdin string, name string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	start := time.Now()
	var out []byte
	var err error
	if name == "nft" { // has a copy for when an update breaks it
		var o, e []byte
		o, e, err = rescue.NFT.Run(ctx, stdin, args...)
		out = append(o, e...)
	} else {
		cmd := exec.CommandContext(ctx, name, args...)
		cmd.Stdin = strings.NewReader(stdin)
		out, err = cmd.CombinedOutput()
	}
	// Never stdin: it may hold passwords. A question about a unit changes nothing
	// and is asked over and over: noted, it would be written to disk each time.
	if !(name == "systemctl" && len(args) > 0 && args[0] == "is-active") {
		trace.Detail("ran %s %s: %s, %.2f s", name, strings.Join(args, " "), outcome(err, out), time.Since(start).Seconds())
	}
	if err != nil {
		return fmt.Errorf("%s: %v: %s", name, err, bytes.TrimSpace(out))
	}
	return nil
}

func outcome(err error, out []byte) string {
	if err != nil {
		if len(out) > 600 { // the end says why
			out = out[len(out)-600:]
		}
		return "failed, " + err.Error() + " (" + strings.Join(strings.Fields(string(out)), " ") + ")"
	}
	return "done"
}

var (
	ErrConflict = errors.New("the draft was changed elsewhere, reload the page")
	ErrPending  = errors.New("an earlier change is still waiting to be confirmed")
)

type Engine struct {
	ownMu    sync.Mutex // what ports with VLANs move by themselves, see own.go
	counting string
	ownDevs  []string
	own      map[string]sysinfo.Own
	ownAt    time.Time
	changer  atomic.Pointer[string] // who last changed our table, for Audit
	// LeaseFile is where dnsmasq keeps the addresses it gave out.
	LeaseFile string
	wanLost   bool // the other machine of the pair reaches more WANs
	names     aliasNames
	wgUp      map[string]string // WireGuard peers connected at the last look
	holds     holder            // blocks for good and devices cut off
	mu        sync.Mutex
	// Who may dial in, set once the user list is open.
	pppMu    sync.Mutex
	pppUsers func() []pppoe.Account
	paths    Paths
	run      Runner
	res      compile.Resolver
	// Holder says which device of a network already has an address.
	Holder   func(dev string, ip netip.Addr) string
	running  *config.Config // confirmed
	draft    *config.Config
	rev      int
	trial    *config.Config // applied, not yet confirmed
	deadline time.Time
	timer    *time.Timer
	loaded   string // ruleset text currently in the kernel
	lastErr  string
	kernel   Kernel // nil disables read-back checks
	baseline string // our table as the kernel printed it right after loading
	boot     string // expected content of the boot ruleset file
	disk     string // expected content of the config file
	audit    AuditState
	snaps    *snapshot.Store
	checked  time.Time // when a backup was last considered
	Timeout  time.Duration
	AddrWait time.Duration
	// BeforeLoad is called before the rules in the kernel are replaced. It must
	// not call the engine.
	BeforeLoad func()
	// Overlays are the tunnel cards of plugins. It must not call the engine.
	Overlays func() []compile.Overlay
	// GuestDevices are the guests, their addresses and the blocked devices. It
	// must not call the engine.
	GuestDevices func() (guests, addresses, blocked []string)
	// CardMAC returns the MAC address a card uses now, or "".
	CardMAC func(dev string) string
	// Cards lists the network cards of this machine.
	Cards func() ([]nic.Card, error)
	// Links lists its network devices, VLANs and bridges included.
	Links   func() ([]nic.Link, error)
	Hostapd func() bool
	SSHD    func() sshd.State
	// Answers reports whether the SSH server greets on a port of this machine.
	Answers  func(port int) bool
	greeted  atomic.Pointer[greeting] // the last answer, see answeredLately
	OnAir    func(dev string) bool    // whether a Wi-Fi card transmits
	WiFiWait time.Duration
	// VPN makes the kernel match the device; nil removes it.
	VPN        func(*wg.Device) error
	dnsStopped bool   // while cards change their names
	at         string // the step of activate
	reader     string // the nft that read the baseline
	restoring  bool   // going back: a missing card must not keep the rest from returning
	vpnErr     string // last failure of the regular check
	// Lists holds the downloaded block lists.
	Lists *blocklist.Store
	Geo   *geoip.Store

	// Card and Queue look at network cards; nil asks the system.
	Card  func(name string) error
	Queue func(dev string) string

	shaped       map[string]shapedDev // by ifb name
	shapeChecked bool
	active       map[string]bool // which scheduled rules count, by rule ID
	// Now is the clock schedules are read from; nil asks the system.
	Now         func() time.Time
	shapeFailed map[string]shapeFault
	shapeErr    string
	block       blocked // what of them is in the kernel
	blockErr    string
	flushed     time.Time // when the log was last moved from RAM to the disk
	tidied      time.Time // when a nearly full disk was last cleaned
	aged        time.Time // when old logs were last removed

	dnsMu    sync.Mutex
	dns      dnsWatch                                                    // whether encrypted DNS still answers
	dnsProbe func(context.Context, *config.Config, bool) []sysinfo.Probe // nil asks the servers
}

func applyVPN(d *wg.Device) error {
	if d == nil {
		return wg.Remove(config.VPNDevice)
	}
	return wg.Apply(d)
}

func cardMAC(dev string) string {
	i, err := net.InterfaceByName(dev)
	if err != nil {
		return ""
	}
	return i.HardwareAddr.String()
}

func New(p Paths, run Runner, res compile.Resolver, k Kernel) (*Engine, error) {
	b, err := os.ReadFile(p.Config)
	if err != nil {
		return nil, err
	}
	c, err := config.Parse(b)
	if err != nil {
		return nil, err
	}
	c.Unseal()
	if err := c.Validate(); err != nil {
		return nil, err
	}
	e := &Engine{paths: p, run: run, res: res, running: c, draft: c.Clone(), Timeout: 60 * time.Second, AddrWait: 10 * time.Second, CardMAC: cardMAC, Cards: nic.Detect, Links: nic.Links, Hostapd: HasHostapd, SSHD: sshd.Read, Answers: sshAnswers, OnAir: onAir, WiFiWait: 8 * time.Second, VPN: applyVPN, kernel: k, disk: string(b), snaps: Snapshots(p), checked: time.Now(), Lists: blocklist.New(filepath.Join(p.State, "lists")), Geo: geoip.New(filepath.Join(p.State, "geoip"))}
	e.Lists.Changed = e.ReloadBlocklists
	e.loadIncidents()
	e.reportRepairs()
	if b, err := os.ReadFile(p.draft()); err == nil {
		if d, err := config.Parse(b); err == nil {
			if d.Unseal(); d.Validate() == nil {
				d.Admin = c.Admin
				e.draft = d
			}
		}
	}
	e.logIf(e.encryptFiles())
	return e, nil
}

// encryptFiles rewrites files from before encryption, or from when it was not
// available, that still hold a readable password.
func (e *Engine) encryptFiles() error {
	if !secret.Ready() {
		return nil
	}
	if err := e.snaps.Rewrite("config.json", func(b []byte) []byte {
		c, err := config.Parse(b)
		if err != nil || c.Equal(c.Seal()) {
			return nil
		}
		n, _ := json.MarshalIndent(c.Seal(), "", "  ")
		return n
	}); err != nil {
		return err
	}
	for _, f := range []string{e.paths.Config, e.paths.draft()} {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		c, err := config.Parse(b)
		if err != nil || c.Equal(c.Seal()) {
			continue
		}
		n, _ := json.MarshalIndent(c.Seal(), "", "  ")
		if err := writeFile(f, n); err != nil {
			return err
		}
		if f == e.paths.Config {
			e.disk = string(n)
		}
	}
	// Written here rather than by activate, which would restart the connection.
	if b, err := os.ReadFile(e.paths.PPPoE); err == nil && string(b) == compile.PPPoE(e.running) {
		return writeFile(e.paths.PPPoE, []byte(compile.PPPoE(e.running.Seal())))
	}
	return nil
}

// Start loads the confirmed config into the system.
func (e *Engine) Start() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	compile.SetInCharge(takeHAState())
	compile.SetYield(e.Maintenance())
	if err := e.activate(e.running, nil); err != nil {
		return err
	}
	err := e.writeBoot()
	if len(e.snaps.List()) == 0 { // from the first start on there is something to go back to
		_, berr := e.backup()
		e.logIf(berr)
	}
	return err
}

func (e *Engine) writeBoot() error {
	e.boot = e.loaded
	return errors.Join(e.writeLinks(), writeFile(e.paths.Ruleset(), []byte(e.boot)))
}

// Report shows err in the UI.
func (e *Engine) Report(err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.lastErr = err.Error()
}

// Refresh reloads rules when a dynamic interface address changed.
func (e *Engine) Refresh() {
	e.mu.Lock()
	defer e.mu.Unlock()
	cur := e.running
	if e.trial != nil {
		cur = e.trial
	}
	e.checkVPN(cur)
	e.ipsec(cur, cur)        // its certificate follows the address when none was entered
	e.blocklists(cur, false) // the addresses of WAN, which are never blocked, may have changed
	ended := e.schedules(cur)
	e.shape(cur)
	e.countPorts(cur)
	rs, err := e.ruleset(cur)
	if err != nil {
		trace.Detail("the rules cannot be made for the present addresses: %v", err)
		return
	}
	if rs == e.loaded {
		return
	}
	defer e.cut(cur, ended) // once the new rules are in
	trace.Detail("an address changed, loading the rules again")
	if err := e.load(rs); err != nil {
		if e.lastErr != err.Error() {
			trace.Errorf("loading the rules for the new addresses: %v", err)
		}
		e.lastErr = err.Error()
		return
	}
	if e.trial == nil {
		e.logIf(e.writeBoot())
	}
}

// checkVPN brings the device back if something removed or changed it.
func (e *Engine) checkVPN(c *config.Config) {
	d, msg := compile.VPN(c, e.res), ""
	if d == nil {
		e.vpnErr = ""
		return
	}
	if err := e.VPN(d); err != nil {
		msg = "VPN: " + err.Error()
	}
	if msg != "" && msg != e.vpnErr { // not every 15 seconds
		trace.Errorf("%s", msg)
	}
	e.vpnErr = msg
}

// activate makes c live. prev, when known, limits service restarts to what changed.
func (e *Engine) activate(c, prev *config.Config) error {
	start := time.Now()
	err := e.steps(c, prev)
	if err != nil {
		trace.Errorf("activating the configuration failed at %q after %.1f s: %v", e.at, time.Since(start).Seconds(), err)
	} else {
		trace.Detail("the configuration is active after %.1f s", time.Since(start).Seconds())
	}
	return err
}

// step says what activate is doing.
func (e *Engine) step(name string) {
	e.at = name
	trace.Detail("activating: %s", name)
}

func (e *Engine) steps(c, prev *config.Config) error {
	e.step("firewall rules")
	rs, err := e.ruleset(c)
	if err != nil {
		return err
	}
	if err := e.load(rs); err != nil {
		return err
	}
	e.step("block lists")
	e.blocklists(c, prev == nil)
	var late error
	if err := e.ssh(c, prev); err != nil {
		if prev != nil && !e.restoring {
			return err
		}
		// Never a reason to leave the network down.
		trace.Errorf("%v", err)
		late = err
	}
	e.step("network cards")
	moved, redial, err := e.nameCards(c, prev)
	if err != nil {
		return err
	}
	if np := compile.Netplan(c); prev == nil || len(moved) > 0 || networkChanged(c, prev) {
		drops, err := e.writeDropIns(c)
		if err != nil {
			return err
		}
		if cur, _ := os.ReadFile(e.paths.Netplan); drops || len(moved) > 0 || string(cur) != np {
			e.step("network settings")
			if err := writeOrRemove(e.paths.Netplan, np); err != nil {
				return err
			}
			had := e.addressed(c, prev)
			again, err := e.setMACs(c)
			if err != nil {
				return err
			}
			redial = redial || again
			// systemd raises or lowers an MTU but does not go back to the default.
			if prev != nil {
				old := mtus(prev)
				for dev, m := range mtus(c) {
					if m == 0 && old[dev] != 0 {
						e.logIf(e.run("", "ip", "link", "set", "dev", dev, "mtu", "1500"))
					}
				}
			}
			// Nor does it take away IPv6 addresses it was given under the old
			// settings; they would stay for as long as the provider allowed.
			for _, i := range c.Interfaces {
				o := prev.Iface(i.ID)
				if o == nil || o.Port != i.Port || i.Mode == "external" || o.Mode == "pppoe" || o.IPv6.Mode == "" || o.IPv6.Mode == "static" || (o.IPv6.Mode == i.IPv6.Mode && o.IPv6.Subnet == i.IPv6.Subnet && o.IPv6.PrefixOnly == i.IPv6.PrefixOnly && !i.Disabled) {
					continue
				}
				e.logIf(e.run("", "ip", "-6", "addr", "flush", "dev", i.Device, "scope", "global", "dynamic"))
				e.logIf(e.run("", "ip", "-6", "route", "flush", "dev", i.Device, "proto", "ra"))
			}
			// Run outside this service's sandbox. "networkctl reload" is gentler than
			// "netplan apply": cards are reconfigured in place and open connections
			// survive, though netplan rewrites every file so all cards take part.
			reload := "netplan generate && networkctl reload"
			if len(moved) > 0 { // the files may be the same, but not the cards
				reload += " && networkctl reconfigure " + strings.Join(moved, " ")
			}
			if err := e.run("", "systemd-run", "--quiet", "--wait", "--collect", "--pipe",
				"/bin/sh", "-c", reload); err != nil {
				return err
			}
			e.step("waiting for addresses")
			if err := e.waitAddresses(c, had); err != nil {
				if !e.restoring {
					return err
				}
				late = err // reported, but PPPoE, DNS and DHCP still have to come back
			}
			e.linkLocal(c)
			e.priorities(c, prev)
			// Addresses may have changed, so references like lan:net must be recompiled.
			if rs, err := e.ruleset(c); err == nil && rs != e.loaded {
				if err := e.load(rs); err != nil {
					return err
				}
			}
		}
	}
	if pp := compile.PPPoE(c); prev == nil || redial || pp != compile.PPPoE(prev) {
		sealed := compile.PPPoE(c.Seal())
		if cur, _ := os.ReadFile(e.paths.PPPoE); string(cur) != sealed || redial {
			e.step("PPPoE")
			if err := writeOrRemove(e.paths.PPPoE, sealed); err != nil {
				return err
			}
			verb := "restart"
			if pp == "" {
				verb = "stop"
			} else if several(pp) || several(string(cur)) { // leaves those alone that did not change
				verb = "reload-or-restart"
			}
			if err := e.run("", "systemctl", verb, "aisense-pppoe"); err != nil {
				return err
			}
		}
	}
	if rc := compile.Resolved(c); prev == nil || rc != compile.Resolved(prev) || c.DNS.Strict && e.dnsInPlain() {
		e.resetDNSPlain()
		if cur, _ := os.ReadFile(e.paths.Resolved); string(cur) != rc {
			e.step("DNS encryption")
			if err := e.writeResolved(rc); err != nil {
				return err
			}
		}
	}
	e.recursion(c, prev == nil) // before dnsmasq is told to ask it
	had := e.block.names != ""
	names := e.blockNames(c)
	quiet := e.quietDNS(c)
	if dm := e.dnsmasqConf(c); prev == nil || quiet || e.dnsStopped || names || had != (e.block.names != "") || compile.Dnsmasq(c) != compile.Dnsmasq(prev) || c.Blocklists.NoNameLog != prev.Blocklists.NoNameLog || c.DNS.LogQueries != prev.DNS.LogQueries {
		if cur, _ := os.ReadFile(e.paths.Dnsmasq); quiet || e.dnsStopped || string(cur) != dm {
			e.step("DNS and DHCP")
			if err := writeFile(e.paths.Dnsmasq, []byte(dm)); err != nil {
				return err
			}
			if err := e.run("", "systemctl", "restart", "dnsmasq"); err != nil {
				return err
			}
			e.dnsStopped = false
		} else if names {
			e.step("blocked names")
			if err := e.reloadNames(); err != nil {
				return err
			}
		}
	}
	if err := e.clock(c, prev); err != nil {
		if prev != nil && !e.restoring {
			return err
		}
		trace.Errorf("%v", err) // never a reason to leave the network down
		late = err
	}
	e.step("bandwidth")
	e.shape(c)
	e.step("UPnP")
	e.upnp(c, prev)
	e.step("OpenVPN")
	e.openvpn(c, prev)
	e.openvpnClients(c, prev)
	e.pppoeServer(c, prev)
	e.cpuSleep(c, prev)
	e.ha(c)
	e.ipsec(c, prev)
	e.journald(c)
	e.ubuntuAuto(c)
	e.states(c)
	e.advanced(c)
	e.offload(c, prev)
	e.step("Wi-Fi")
	if err := e.wifi(c, prev, len(moved) > 0); err != nil {
		if prev != nil {
			return err
		}
		trace.Errorf("%v", err)
		e.lastErr = err.Error()
	}
	e.step("VPN")
	// Last, so that a problem with it cannot keep the rest from starting.
	if err := e.VPN(compile.VPN(c, e.res)); err != nil {
		return fmt.Errorf("VPN: %w", err)
	}
	return late
}

func networkChanged(a, b *config.Config) bool {
	return compile.Netplan(a) != compile.Netplan(b) || !maps.Equal(compile.NetworkdDropIns(a), compile.NetworkdDropIns(b))
}

// writeDropIns reports whether any file had to change.
func (e *Engine) writeDropIns(c *config.Config) (changed bool, err error) {
	if e.paths.Networkd == "" {
		return false, nil
	}
	want := compile.NetworkdDropIns(c)
	old, _ := filepath.Glob(filepath.Join(e.paths.Networkd, "10-netplan-*.network.d", "aisense.conf"))
	vl, _ := filepath.Glob(filepath.Join(e.paths.Networkd, "10-netplan-*.netdev.d", "aisense.conf"))
	for _, f := range append(old, vl...) { // of devices that are gone
		if name, err := filepath.Rel(e.paths.Networkd, f); err == nil && want[name] == "" {
			want[name] = ""
		}
	}
	for name, s := range want {
		f := filepath.Join(e.paths.Networkd, name)
		if cur, _ := os.ReadFile(f); string(cur) == s {
			continue
		}
		changed = true
		if s == "" {
			if err = os.Remove(f); err == nil && strings.HasSuffix(filepath.Dir(f), ".d") {
				err = os.Remove(filepath.Dir(f))
			}
		} else if err = os.MkdirAll(filepath.Dir(f), 0o755); err == nil {
			err = WriteFile(f, []byte(s), 0o644) // systemd-networkd is not root
		}
		if err != nil {
			return changed, err
		}
	}
	return changed, nil
}

// setMACs gives each managed card the MAC address it should show. systemd
// applies a new one as well, but never goes back to the card's own. It reports
// whether PPPoE was stopped and has to be started again.
func (e *Engine) setMACs(c *config.Config) (redial bool, err error) {
	for _, i := range c.Interfaces {
		cur := e.CardMAC(i.Device)
		if i.Mode == "external" || i.MAC == "" || i.Port != "" || cur == "" || cur == i.WireMAC() {
			continue
		}
		if i.Type == "wan" {
			// Close the session under the old MAC, or the provider keeps it
			// open for minutes and may refuse the new one.
			if err := e.hangUpOn(i.Device); err != nil {
				return false, err
			}
			redial = redial || i.Mode == "pppoe" && !i.Disabled
		}
		set := []string{"link", "set", "dev", i.Device, "address", i.WireMAC()}
		if e.run("", "ip", set...) == nil {
			continue
		}
		// Some drivers only accept it while the card is down.
		if err := e.run("", "ip", "link", "set", "dev", i.Device, "down"); err != nil {
			return redial, err
		}
		err := e.run("", "ip", set...)
		if up := e.run("", "ip", "link", "set", "dev", i.Device, "up"); err == nil {
			err = up
		}
		if err != nil {
			return redial, fmt.Errorf("card %s does not accept MAC %s: %w", i.Device, i.WireMAC(), err)
		}
	}
	return redial, nil
}

// addressed lists cards that have an IPv4 address now and whose settings are
// not changing, so they must still have one afterwards.
func (e *Engine) addressed(c, prev *config.Config) []string {
	var out []string
	if e.res == nil || prev == nil {
		return out
	}
	for _, i := range c.Interfaces {
		o := prev.Iface(i.ID)
		if o != nil && strings.EqualFold(o.MAC, i.MAC) && o.Port == i.Port && !i.Disabled && !o.Disabled && o.Mode == i.Mode && o.Address == i.Address && (o.WireMAC() == i.WireMAC() || i.Mode == "static") && e.hasIPv4(i.L3(), "") {
			out = append(out, i.L3())
		}
	}
	return out
}

func (e *Engine) hasIPv4(dev, want string) bool {
	for _, p := range e.res(dev) {
		if p.Addr().Is4() && (want == "" || p.String() == want) {
			return true
		}
	}
	return false
}

// waitAddresses fails if a static address did not appear or a card in had lost
// its address, which makes the caller restore the previous config.
func (e *Engine) waitAddresses(c *config.Config, had []string) error {
	if e.res == nil {
		return nil
	}
	missing := ""
	for t := time.Now().Add(e.AddrWait); ; time.Sleep(200 * time.Millisecond) {
		missing = ""
		for _, i := range c.Interfaces {
			if (i.Mode == "static" && !i.Disabled && !e.hasIPv4(i.Device, i.Address)) || (slices.Contains(had, i.L3()) && !e.hasIPv4(i.L3(), "")) {
				missing = i.L3()
			}
		}
		if missing == "" {
			return nil
		}
		if time.Now().After(t) {
			return fmt.Errorf("card %s has no IP address after the network change", missing)
		}
	}
}

// Check dry-runs a config without touching the system.
func (e *Engine) Check(c *config.Config) error {
	rs, err := e.ruleset(c)
	if err != nil {
		return err
	}
	if err := e.run(rs, "nft", "-c", "-f", "-"); err != nil {
		return err
	}
	if b := compile.Blocklists(c, e.res); b != "" {
		return e.run(b, "nft", "-c", "-f", "-")
	}
	return nil
}

func (e *Engine) Apply() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.trial != nil {
		return ErrPending
	}
	next := e.draft.Clone()
	if err := e.freeAddresses(next, e.running); err != nil {
		return err
	}
	if err := e.Check(next); err != nil {
		return err
	}
	if err := e.activate(next, e.running); err != nil {
		if rerr := e.restore(next); rerr != nil {
			return fmt.Errorf("%w; restoring also failed: %v", err, rerr)
		}
		return fmt.Errorf("%w; the previous configuration was restored", err)
	}
	d := e.Timeout
	if networkChanged(next, e.running) || compile.PPPoE(next) != compile.PPPoE(e.running) {
		d *= 3 // the admin may have to reconnect on a new address
	}
	e.trial, e.deadline, e.lastErr = next, time.Now().Add(d), ""
	// Noted now: a time that begins before the next look would else go unseen.
	e.schedules(next)
	e.cutNew(next, e.running)
	e.timer = time.AfterFunc(d, func() {
		e.mu.Lock()
		defer e.mu.Unlock()
		// Not when more time was given just as this one ran out.
		if e.trial == next && !time.Now().Before(e.deadline) {
			e.rollback("Not confirmed in time, so the previous configuration was restored.")
		}
	})
	return nil
}

func (e *Engine) Confirm() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.trial == nil {
		return errors.New("no change is waiting to be confirmed")
	}
	next := e.trial
	next.Admin = e.running.Admin // the password may have changed meanwhile
	if err := e.save(next); err != nil {
		return err
	}
	e.timer.Stop()
	e.trial, e.running = nil, next
	e.Lists.Prune(slices.Concat(next.Blocklists.Lists, e.draft.Blocklists.Lists))
	return e.writeBoot()
}

// Extend gives a trial one more period of the usual length. Somebody has to
// ask each time, so a change that locks everybody out still goes back.
func (e *Engine) Extend() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.trial == nil {
		return errors.New("no change is waiting to be confirmed")
	}
	e.deadline = e.deadline.Add(e.Timeout)
	e.timer.Reset(time.Until(e.deadline))
	return nil
}

func (e *Engine) Rollback() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.trial == nil {
		return errors.New("no change is waiting to be confirmed")
	}
	return e.rollback("The previous configuration was restored as requested.")
}

// restore goes back to the confirmed config after from was tried.
func (e *Engine) restore(from *config.Config) error {
	e.restoring = true
	defer func() { e.restoring = false }()
	return e.activate(e.running, from)
}

func (e *Engine) rollback(msg string) error {
	e.timer.Stop()
	from := e.trial
	e.trial = nil
	err := e.restore(from)
	if err != nil {
		msg = "Restoring the previous configuration failed: " + err.Error()
	}
	e.lastErr = msg
	trace.Warnf("%s", msg)
	return err
}

func (e *Engine) save(c *config.Config) error {
	b, _ := json.MarshalIndent(c.Seal(), "", "  ")
	if err := writeFile(e.paths.Config, b); err != nil {
		return err
	}
	e.disk = string(b)
	return nil
}

// LoadHistory puts an old config into the draft; it still has to be applied.
func (e *Engine) LoadHistory(name string) error {
	f, err := e.snaps.Get(name)
	if err != nil {
		return err
	}
	b := f["config.json"]
	c, err := config.Parse(b)
	if err != nil {
		return err
	}
	c.Unseal()
	return e.setDraft(c, -1, c.Clone())
}

// Confirmed returns the confirmed config with readable passwords, for a backup.
func (e *Engine) Confirmed() (*config.Config, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.running.Locked() {
		return nil, secret.ErrLocked
	}
	return e.running.Clone(), nil
}

// Restore puts a config from a backup, perhaps of another machine, into the
// draft. notes tell the admin what is different here.
func (e *Engine) Restore(c *config.Config) (notes []string, err error) {
	e.mu.Lock()
	n, notes := c.MoveTo(e.running)
	if e.haveCards(c) { // the same machine, set up again: everything fits as it is
		n, notes = c.Clone(), nil
		n.Admin = e.running.Admin
		if e.checkCards(n) != nil {
			n, notes = c.MoveTo(e.running)
		}
	}
	e.mu.Unlock()
	return notes, e.setDraft(n, -1, c)
}

func (e *Engine) SetDraft(c *config.Config, rev int) error { return e.setDraft(c, rev) }

// had are configurations whose overlaps are old ones, such as a loaded backup.
func (e *Engine) setDraft(c *config.Config, rev int, had ...*config.Config) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if rev >= 0 && rev != e.rev {
		return ErrConflict
	}
	c.Admin = e.running.Admin
	c.Normalize()
	e.nameByMachine(c)
	// Snapshot blanks this password, so blank means "unchanged".
	for i := range c.Interfaces {
		n := &c.Interfaces[i]
		if o := e.draft.Iface(n.ID); o != nil && n.PPPoE.User != "" && n.PPPoE.Password == "" {
			n.PPPoE.Password = o.PPPoE.Password
		}
	}
	for i := range c.Wireless {
		if o := e.draft.WiFi(c.Wireless[i].MAC); o != nil && c.Wireless[i].Password == "" {
			c.Wireless[i].Password = o.Password
		}
	}
	// Blank means unchanged; without an account there is no key to keep.
	if b := &c.Blocklists; b.GeoAccount == "" {
		b.GeoKey = ""
	} else if b.GeoKey == "" {
		b.GeoKey = e.draft.Blocklists.GeoKey
	}
	for i := range c.DDNS {
		for _, o := range e.draft.DDNS {
			if d := &c.DDNS[i]; o.ID == d.ID && d.Password == "" && o.Provider == d.Provider {
				d.Password = o.Password
			}
		}
	}
	if a := &c.ACME; a.Token == "" && a.Provider == e.draft.ACME.Provider {
		a.Token = e.draft.ACME.Token
	}
	c.SNMP.KeepSecrets(&e.draft.SNMP)
	c.KeepNotifySecrets(e.draft)
	c.KeepOffboxSecrets(e.draft)
	c.KeepAuthSecrets(e.draft)
	c.VPN.KeepSecrets(&e.draft.VPN)
	c.OpenVPN.KeepSecrets(&e.draft.OpenVPN)
	for i := range c.OpenVPN.Users {
		if u := &c.OpenVPN.Users[i]; u.Password != "" {
			hash, err := password.Hash(u.Password)
			if err != nil {
				return fmt.Errorf("OpenVPN of %s: %w", u.Name, err)
			}
			u.PassHash, u.Password = hash, ""
		}
	}
	c.PickNetworks()
	c.VPN.Complete()
	c.OpenVPN.Complete()
	c.IPsec.KeepSecrets(&e.draft.IPsec)
	c.IPsec.Complete()
	// A profile and password left blank stay, for the same connection.
	for i := range c.OpenVPNClients {
		for _, o := range e.draft.OpenVPNClients {
			if x := &c.OpenVPNClients[i]; o.ID == x.ID {
				if x.Profile == "" {
					x.Profile = o.Profile
				}
				if x.Password == "" && x.User == o.User && x.User != "" {
					x.Password = o.Password
				}
			}
		}
	}
	if err := e.checkCards(c); err != nil {
		return err
	}
	if err := config.NewOverlap(c, append(had, e.running, e.draft)...); err != nil {
		return err
	}
	if err := e.Check(c); err != nil {
		return err
	}
	return e.storeDraft(c)
}

func (e *Engine) storeDraft(c *config.Config) error {
	b, _ := json.MarshalIndent(c.Seal(), "", "  ")
	if err := writeFile(e.paths.draft(), b); err != nil {
		return err
	}
	e.draft = c
	e.rev++
	return nil
}

// Changes lists what a proposed configuration would alter of the draft.
func (e *Engine) Changes(next *config.Config) []config.Change {
	e.mu.Lock()
	defer e.mu.Unlock()
	return config.Diff(e.draft, next)
}

// Propose dry-runs operations against the current draft.
func (e *Engine) Propose(ops []config.Operation) (*config.Config, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.tryOps(ops)
}

func (e *Engine) tryOps(ops []config.Operation, secrets ...map[string]string) (*config.Config, error) {
	n, err := e.draft.ApplyOpsWith(ops, secrets)
	if err == nil {
		err = e.checkCards(n)
	}
	if err != nil {
		return nil, err
	}
	if err := config.NewOverlap(n, e.running, e.draft); err != nil {
		return nil, err
	}
	return n, e.Check(n)
}

// ApplyOps merges approved operations into the draft (not into the system).
func (e *Engine) ApplyOps(ops []config.Operation, secrets ...map[string]string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	n, err := e.tryOps(ops, secrets...)
	if err != nil {
		return err
	}
	return e.storeDraft(n)
}

func (e *Engine) Discard() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.storeDraft(e.running.Clone())
}

func (e *Engine) SetPassword(hash string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	n := e.running.Clone()
	n.Admin.PasswordHash = hash
	if err := e.save(n); err != nil {
		return err
	}
	e.running, e.draft.Admin = n, n.Admin
	return nil
}

type Snapshot struct {
	Shadowed map[string]string `json:"shadowed,omitempty"` // rules of the draft that can never apply
	Draft    *config.Config    `json:"config"`
	Rev      int               `json:"rev"`
	Dirty    bool              `json:"dirty"`
	Pending  bool              `json:"pending"`
	Seconds  int               `json:"seconds_left"`
	Live     map[string]string `json:"live_addresses"` // interface ID to the address in effect
	Message  string            `json:"message"`
	Warnings []string          `json:"warnings"`
	Audit    AuditState        `json:"audit"`
	// Saved names the secrets there are, which the page shows as dots.
	Saved []string `json:"saved"`
	// Changed is when the configuration in effect was last written.
	Changed time.Time `json:"changed,omitzero"`
}

// savedSecrets lists which passwords and keys c holds, never what they are.
func savedSecrets(c *config.Config) []string {
	l := []string{}
	for _, i := range c.Interfaces {
		if i.PPPoE.Password != "" {
			l = append(l, "pppoe:"+i.ID)
		}
	}
	for _, w := range c.Wireless {
		if w.Password != "" {
			l = append(l, "wifi:"+w.MAC)
		}
	}
	if c.Blocklists.GeoKey != "" {
		l = append(l, "geo")
	}
	if c.ACME.Token != "" {
		l = append(l, "acme")
	}
	for _, d := range c.DDNS {
		if d.Password != "" {
			l = append(l, "ddns:"+d.ID)
		}
	}
	for _, u := range c.OpenVPN.Users {
		if u.PassHash != "" {
			l = append(l, "ovpnuser:"+u.ID)
		}
	}
	for _, x := range c.OpenVPNClients {
		if x.Profile != "" {
			l = append(l, "ovpnfile:"+x.ID)
		}
		if x.Password != "" {
			l = append(l, "ovpnpass:"+x.ID)
		}
	}
	for _, x := range c.IPsec.Tunnels {
		if x.PSK != "" {
			l = append(l, "ipsecpsk:"+x.ID)
		}
	}
	for _, x := range c.IPsec.Mobile.Users {
		if x.Password != "" {
			l = append(l, "ipsecpass:"+x.ID)
		}
	}
	for name, x := range map[string]string{"snmp:password": c.SNMP.Password, "snmp:privacy": c.SNMP.Privacy, "snmp:community": c.SNMP.Community} {
		if x != "" {
			l = append(l, name)
		}
	}
	l = append(l, c.AuthSecrets()...)
	return append(append(l, c.NotifySecrets()...), c.OffboxSecrets()...)
}

// Draft is a copy of the settings being edited, secrets included.
func (e *Engine) Draft() *config.Config {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.draft.Clone()
}

// Snapshot returns copies; secrets are removed from the draft.
func (e *Engine) Snapshot() Snapshot {
	e.mu.Lock()
	defer e.mu.Unlock()
	live := e.running
	s := Snapshot{Rev: e.rev, Message: e.lastErr, Pending: e.trial != nil, Audit: e.auditCopy()}
	if s.Pending {
		live = e.trial
		s.Seconds = max(0, int(time.Until(e.deadline).Seconds()))
	}
	s.Dirty = !e.draft.Equal(live)
	s.Shadowed = e.draft.Shadowed()
	s.Live = map[string]string{}
	for _, i := range live.Interfaces {
		s.Live[i.ID] = i.Address
	}
	s.Draft = e.draft.Clone()
	s.Draft.Admin.PasswordHash = ""
	s.Saved = savedSecrets(s.Draft)
	if f, err := os.Stat(e.paths.Config); err == nil {
		s.Changed = f.ModTime()
	}
	for i := range s.Draft.Interfaces {
		s.Draft.Interfaces[i].PPPoE.Password = ""
	}
	for i := range s.Draft.Wireless {
		s.Draft.Wireless[i].Password = ""
	}
	s.Draft.VPN.HideSecrets()
	s.Draft.OpenVPN.HideSecrets()
	s.Draft.IPsec.HideSecrets()
	for i := range s.Draft.OpenVPNClients {
		s.Draft.OpenVPNClients[i].Profile, s.Draft.OpenVPNClients[i].Password = "", ""
	}
	s.Draft.SNMP.HideSecrets()
	s.Draft.HideNotifySecrets()
	s.Draft.HideOffboxSecrets()
	s.Draft.HideAuthSecrets()
	s.Draft.ACME.Token = ""
	s.Draft.Blocklists.GeoKey = ""
	for i := range s.Draft.DDNS {
		s.Draft.DDNS[i].Password = ""
	}
	s.Warnings = append([]string{}, s.Draft.Warnings()...)
	if !secret.Ready() {
		s.Warnings = append(s.Warnings, "Passwords are not encrypted on disk because the encryption key could not be loaded. See the AiSense log.")
	}
	if live.PPPoELocked() || e.draft.PPPoELocked() {
		s.Warnings = append(s.Warnings, "The PPPoE password was saved on another machine and cannot be decrypted here. Enter it again under Interfaces, WAN.")
	}
	if live.WiFiLocked() || e.draft.WiFiLocked() {
		s.Warnings = append(s.Warnings, "The Wi-Fi password was saved on another machine and cannot be decrypted here. Enter it again under Interface assignments, Wireless.")
	}
	if live.VPN.Locked() || e.draft.VPN.Locked() {
		s.Warnings = append(s.Warnings, "The VPN is off because its keys were saved on another machine and cannot be decrypted here. Load your backup file, or remove all devices, turn the VPN off, save, and start again.")
	}
	if e.blockErr != "" {
		s.Warnings = append(s.Warnings, "The block lists could not be loaded: "+e.blockErr)
	}
	if e.shapeErr != "" {
		s.Warnings = append(s.Warnings, "The bandwidth limits could not be set: "+e.shapeErr)
	}
	if e.vpnErr != "" {
		s.Warnings = append(s.Warnings, e.vpnErr)
	}
	if s.Draft.VPN.Enabled && !deps.WireGuard() {
		s.Warnings = append(s.Warnings, "The kernel has no WireGuard driver, so the VPN cannot run. Install it: sudo apt install linux-modules-extra-$(uname -r)")
	}
	for _, m := range deps.Check() {
		s.Warnings = append(s.Warnings, fmt.Sprintf("%s is missing on this machine. Reinstall it: sudo apt install %s", m.What, m.Package))
	}
	if slices.ContainsFunc(s.Draft.WANs(), func(w config.Interface) bool { return w.Mode == "pppoe" }) && !deps.PPPoE() {
		s.Warnings = append(s.Warnings, "The kernel has no PPPoE driver, so WAN will not connect. Install it: sudo apt install linux-modules-extra-$(uname -r)")
	}
	return s
}

func (e *Engine) Admin() config.Admin {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.running.Admin
}

// Live returns a copy of what is in the kernel now, and its ruleset text.
func (e *Engine) Live() (*config.Config, string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.trial != nil {
		return e.trial.Clone(), e.loaded
	}
	return e.running.Clone(), e.loaded
}

func (e *Engine) logIf(err error) {
	if err != nil {
		trace.Errorf("%v", err)
	}
}

func writeOrRemove(path, s string) error {
	if s != "" {
		return writeFile(path, []byte(s))
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func writeFile(path string, b []byte) error { return WriteFile(path, b, 0o600) }

// WriteFile replaces path atomically and durably.
func WriteFile(path string, b []byte, mode os.FileMode) error {
	return snapshot.WriteFile(path, b, mode)
}
