package engine

import (
	"context"
	"fmt"
	"log"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"aisense/internal/compile"
	"aisense/internal/config"
	"aisense/internal/secret"
	"aisense/internal/trace"
)

// HAStateFile holds "master" or "backup", as keepalived last said.
var HAStateFile = "/run/aisense-ha/state"

func NoteHAState(s string) error {
	if err := os.MkdirAll(filepath.Dir(HAStateFile), 0o755); err != nil {
		return err
	}
	return WriteFile(HAStateFile, []byte(s+"\n"), 0o644)
}

// HADir holds what aisense-ha.service and aisense-ha-sync.service read.
func (e *Engine) HADir() string { return filepath.Join(filepath.Dir(e.paths.Config), "ha") }

// ha writes the settings of keepalived and conntrackd and starts, restarts or
// stops them.
func (e *Engine) ha(c *config.Config) {
	dir := e.HADir()
	if !c.HA.Enabled {
		if _, err := os.Stat(dir); err == nil {
			e.logIf(e.run("", "systemctl", "stop", "aisense-ha", "aisense-ha-sync"))
			e.logIf(os.RemoveAll(dir))
			os.Remove(HAStateFile)
			compile.SetInCharge(false)
			e.wanLost = false
		}
		return
	}
	err := os.MkdirAll(dir, 0o700)
	if err != nil {
		trace.Errorf("High availability: %v", err)
		return
	}
	for _, f := range []struct{ file, unit, text string }{
		// The connections first: a machine takes the addresses only afterwards.
		{"conntrackd.conf", "aisense-ha-sync", compile.Conntrackd(c)},
		{"keepalived.conf", "aisense-ha", compile.Keepalived(c)},
	} {
		path := filepath.Join(dir, f.file)
		// Left running when nothing changed, also when AiSense itself starts again:
		// restarting keepalived hands the shared addresses to the other machine.
		if have, _ := os.ReadFile(path); string(have) == f.text && e.run("", "systemctl", "is-active", "--quiet", f.unit) == nil {
			continue
		}
		if err := WriteFile(path, []byte(f.text), 0o600); err != nil {
			trace.Errorf("High availability: %v", err)
			continue
		}
		if err := e.run("", "systemctl", "restart", f.unit); err != nil {
			trace.Errorf("High availability: %s does not start: %v", f.unit, err)
		}
	}
}

// Follow puts the parts of the primary's settings into effect on this machine,
// the secondary, at once: they were tried and confirmed there.
func (e *Engine) Follow(primary *config.Config, parts []string) (changed bool, err error) {
	return e.applySent(func(running, draft *config.Config) (*config.Config, *config.Config, error) {
		// What was edited here and not applied stays in the draft, also in a
		// copied part: once applied it is a change like any other, and the
		// primary asks.
		var untouched []string
		for _, p := range parts {
			if running.TakeFrom(draft, []string{p}).Equal(running) {
				untouched = append(untouched, p)
			}
		}
		return running.TakeFrom(primary, parts), draft.TakeFrom(primary, untouched), nil
	})
}

// FollowWith puts what another machine sent into effect at once. change gets
// the running settings and the draft and returns both anew.
func (e *Engine) FollowWith(change func(running, draft *config.Config) (*config.Config, *config.Config, error)) (bool, error) {
	return e.applySent(change)
}

func (e *Engine) applySent(change func(running, draft *config.Config) (*config.Config, *config.Config, error)) (changed bool, err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.trial != nil {
		return false, ErrPending
	}
	if e.running.Locked() {
		return false, secret.ErrLocked
	}
	next, draft, err := change(e.running.Clone(), e.draft.Clone())
	if err != nil {
		return false, err
	}
	if next.Equal(e.running) {
		return false, nil
	}
	if err := next.Validate(); err != nil {
		return false, fmt.Errorf("these settings do not fit this machine: %w", err)
	}
	if err := e.Check(next); err != nil {
		return false, err
	}
	if err := e.activate(next, e.running); err != nil {
		if rerr := e.restore(next); rerr != nil {
			return false, fmt.Errorf("%w; restoring also failed: %v", err, rerr)
		}
		return false, fmt.Errorf("%w; the previous configuration was restored", err)
	}
	if err := e.save(next); err != nil {
		return false, err
	}
	e.running = next
	e.schedules(next)
	if err := e.storeDraft(draft); err != nil {
		return true, err
	}
	return true, e.writeBoot()
}

// takeHAState learns whether this machine is in charge. Done before the first
// activation too, or the one in charge would drop PPPoE and DHCP for a moment
// whenever AiSense starts again.
func takeHAState() (master bool) {
	b, _ := os.ReadFile(HAStateFile)
	return strings.TrimSpace(string(b)) == "master"
}

// WatchHA acts on a change-over: what only one of the two may do is started
// here or stopped here.
func (e *Engine) WatchHA(ctx context.Context) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		if master := takeHAState(); master != compile.InCharge() {
			e.changeOver(master)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (e *Engine) changeOver(master bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	c := e.running
	if e.trial != nil {
		c = e.trial
	}
	compile.SetInCharge(master)
	if !c.HA.Enabled {
		return
	}
	if master {
		trace.Warnf("High availability: this machine is now in charge")
	} else {
		trace.Warnf("High availability: this machine now stands by")
	}
	if master {
		// The connections it was given by the other one are not yet among those
		// it hands on. Read them from the kernel and send them all, or they break
		// when the other one is back and takes over again.
		conf := filepath.Join(e.HADir(), "conntrackd.conf")
		for _, step := range []string{"-R", "-B"} {
			e.logIf(e.run("", "conntrackd", "-C", conf, step))
		}
	}
	if dm := e.dnsmasqConf(c); e.paths.Dnsmasq != "" {
		if have, _ := os.ReadFile(e.paths.Dnsmasq); string(have) != dm {
			e.logIf(writeFile(e.paths.Dnsmasq, []byte(dm)))
			if master { // dnsmasq reads the leases only when it starts
				e.logIf(e.run("", "systemctl", "stop", "dnsmasq"))
				e.logIf(e.takeLeases())
			}
			e.logIf(e.run("", "systemctl", "restart", "dnsmasq"))
		}
	}
	pp, sealed := compile.PPPoE(c), ""
	if pp != "" {
		sealed = compile.PPPoE(c.Seal())
	}
	if have, _ := os.ReadFile(e.paths.PPPoE); string(have) != sealed {
		e.logIf(writeOrRemove(e.paths.PPPoE, sealed))
		verb := "restart"
		if pp == "" {
			verb = "stop"
		}
		e.logIf(e.run("", "systemctl", verb, "aisense-pppoe"))
	}
	e.pppoeServer(c, c)
	// The calls of this machine to other sites start or stop with the addresses.
	e.openvpnClients(c, c)
	e.ipsec(c, c)
	// Removed on the one that stands by, see Config.Standby.
	if err := e.VPN(compile.VPN(c, e.res)); err != nil {
		trace.Errorf("VPN: %v", err)
	}
}

func (e *Engine) maintenanceFile() string { return filepath.Join(e.paths.State, "ha-maintenance") }
func (e *Engine) peerLeasesFile() string  { return filepath.Join(e.paths.State, "ha-leases") }

// Maintenance says whether the admin asked this machine to leave the shared
// addresses to the other one. It is kept over restarts.
func (e *Engine) Maintenance() bool {
	_, err := os.Stat(e.maintenanceFile())
	return err == nil
}

func (e *Engine) SetMaintenance(on bool) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if on {
		if err := WriteFile(e.maintenanceFile(), []byte("on\n"), 0o600); err != nil {
			return err
		}
	} else if err := os.Remove(e.maintenanceFile()); err != nil && !os.IsNotExist(err) {
		return err
	}
	return e.giveWay()
}

// SetWANLost says whether the other machine reaches more WANs than this one.
func (e *Engine) SetWANLost(lost bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if lost == e.wanLost {
		return
	}
	e.wanLost = lost
	if lost {
		trace.Warnf("High availability: a WAN of this machine is down and works on the other one, which takes over")
	} else {
		log.Printf("High availability: the WANs of this machine are back")
	}
	e.logIf(e.giveWay())
}

// WANLost says what SetWANLost last did.
func (e *Engine) WANLost() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.wanLost
}

// giveWay puts into effect whether keepalived should hold back.
func (e *Engine) giveWay() error {
	c := e.running
	if e.trial != nil {
		c = e.trial
	}
	want := e.wanLost || e.Maintenance()
	if want == compile.Yielding() {
		return nil
	}
	compile.SetYield(want)
	if !c.HA.Enabled {
		return nil
	}
	if err := WriteFile(filepath.Join(e.HADir(), "keepalived.conf"), []byte(compile.Keepalived(c)), 0o600); err != nil {
		return err
	}
	// Stopping hands the shared addresses over at once. Coming back only reads
	// the settings again, so that nothing moves without a need.
	if want {
		return e.run("", "systemctl", "restart", "aisense-ha")
	}
	return e.run("", "systemctl", "kill", "--kill-whom=main", "--signal=HUP", "aisense-ha")
}

// KeepPeerLeases keeps the addresses the machine in charge has given out, so
// that this one knows them when it takes over.
func (e *Engine) KeepPeerLeases(leases string) error {
	if have, _ := os.ReadFile(e.peerLeasesFile()); string(have) == leases {
		return nil
	}
	return WriteFile(e.peerLeasesFile(), []byte(leases), 0o600)
}

// mergeLeases joins two lease files of dnsmasq. Of two leases of one address
// the one that ends later counts. Other lines of own, such as its DUID and IPv6
// leases, stay.
func mergeLeases(own, peer string) string {
	type lease struct {
		ends int64
		line string
	}
	var rest []string
	var order []string
	byIP := map[string]lease{}
	read := func(text string, mine bool) {
		for _, l := range strings.Split(text, "\n") {
			f := strings.Fields(l)
			var ends int64
			ok := len(f) == 5
			if ok {
				n, err := strconv.ParseInt(f[0], 10, 64)
				a, err2 := netip.ParseAddr(f[2])
				ends, ok = n, err == nil && err2 == nil && a.Is4()
			}
			if !ok {
				if mine && len(f) > 0 {
					rest = append(rest, l)
				}
				continue
			}
			had, known := byIP[f[2]]
			if !known {
				order = append(order, f[2])
			}
			if !known || ends > had.ends {
				byIP[f[2]] = lease{ends, l}
			}
		}
	}
	read(own, true)
	read(peer, false)
	var b strings.Builder
	for _, ip := range order {
		b.WriteString(byIP[ip].line + "\n")
	}
	for _, l := range rest {
		b.WriteString(l + "\n")
	}
	return b.String()
}

// takeLeases adds the other machine's leases to those of dnsmasq, which must
// not be running.
func (e *Engine) takeLeases() error {
	peer, err := os.ReadFile(e.peerLeasesFile())
	if err != nil || e.LeaseFile == "" {
		return nil
	}
	own, _ := os.ReadFile(e.LeaseFile)
	// Written in place: the file keeps its owner.
	return WriteFile(e.LeaseFile, []byte(mergeLeases(string(own), string(peer))), 0o644)
}

// TakeIntoDraft puts the parts of the other machine's settings into the draft,
// for the administrator to look at and apply.
func (e *Engine) TakeIntoDraft(other *config.Config, parts []string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	next := e.draft.TakeFrom(other, parts)
	if err := next.Validate(); err != nil {
		return fmt.Errorf("these settings do not fit this machine: %w", err)
	}
	return e.storeDraft(next)
}

// MergeIntoDraft adds to the draft what is new in the parts of the other
// machine's settings. What does not fit beside what is here is refused.
func (e *Engine) MergeIntoDraft(other *config.Config, parts []string, m *config.Merger) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	next := &config.Config{}
	if err := m.Add("", e.draft, e.draft.TakeFrom(other, parts), next); err != nil {
		return err
	}
	if m.Open() > 0 {
		return nil // nothing changes before every question is answered
	}
	next.Normalize()
	if err := next.Validate(); err != nil {
		return fmt.Errorf("the two cannot be merged, keep one of them: %w", err)
	}
	return e.storeDraft(next)
}

// EditDraft changes the draft, for what another machine sent and the
// administrator looks at before applying.
func (e *Engine) EditDraft(change func(draft *config.Config) (*config.Config, error)) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	next, err := change(e.draft.Clone())
	if err != nil {
		return err
	}
	if err := next.Validate(); err != nil {
		return fmt.Errorf("these settings do not fit this machine: %w", err)
	}
	return e.storeDraft(next)
}
