package engine

import (
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"time"

	"aisense/internal/compile"
	"aisense/internal/config"
	"aisense/internal/rescue"
	"aisense/internal/secret"
	"aisense/internal/snapshot"
	"aisense/internal/trace"
)

// Snapshots is the store of automatic copies. They hold the core of AiSense;
// plugins belong to the backup file the admin downloads. Generated files (netplan,
// dnsmasq, PPPoE) are not in it: AiSense writes them again at every start.
func Snapshots(p Paths) *snapshot.Store {
	dir := filepath.Dir(p.Config)
	object := func(b []byte) error { return json.Unmarshal(b, &map[string]any{}) }
	list := func(b []byte) error { return json.Unmarshal(b, &[]map[string]any{}) }
	isPEM := func(b []byte) error {
		if p, _ := pem.Decode(b); p == nil {
			return errors.New("not a certificate or key")
		}
		return nil
	}
	return &snapshot.Store{Dir: p.history(), Files: []snapshot.File{
		// The key comes first: without it the passwords in the others are lost.
		{Name: "secrets.cred", Path: secret.Path(dir), Mode: 0o600, Check: secret.Check},
		{Name: "config.json", Path: p.Config, Mode: 0o600, Check: checkConfig, Required: true},
		{Name: "users.json", Path: filepath.Join(dir, "users.json"), Mode: 0o600, Check: list, Aside: true},
		{Name: "assistant.json", Path: filepath.Join(dir, "assistant.json"), Mode: 0o600, Check: object, Aside: true},
		{Name: "plugins.json", Path: filepath.Join(p.State, "plugins.json"), Mode: 0o600, Check: object, Aside: true, NoCopy: true},
		{Name: "server.key", Path: filepath.Join(dir, "tls", "server.key"), Mode: 0o600, Check: isPEM, Aside: true},
		{Name: "server.crt", Path: filepath.Join(dir, "tls", "server.crt"), Mode: 0o644, Check: isPEM, Aside: true},
		// It changes with every new WAN address, which is not worth a copy.
		{Name: "ruleset.nft", Path: p.Ruleset(), Mode: 0o600, Check: checkRuleset, Required: true, Volatile: true},
	}}
}

func checkConfig(b []byte) error {
	c, err := config.Parse(b)
	if err != nil {
		return err
	}
	return c.Validate()
}

func checkRuleset(b []byte) error {
	s := strings.TrimSpace(string(b))
	if !strings.Contains(s, "table "+compile.Table+" {") || !strings.HasSuffix(s, "}") {
		return errors.New("the rule file is incomplete")
	}
	return nil
}

func (p Paths) repairs() string { return filepath.Join(p.State, "repairs.json") }

// Repair puts back damaged settings files. It runs before anything reads them:
// early at boot and when the service starts. Findings are left for the service
// to show.
func Repair(p Paths) error {
	done, err := Snapshots(p).Repair()
	for _, r := range done {
		if r.From.IsZero() {
			log.Printf("WARNING: %s is damaged and there is no good copy: %s", r.File, r.Reason)
		} else {
			log.Printf("WARNING: %s was damaged and is restored from the copy of %s: %s", r.File, r.From.Local().Format("2006-01-02 15:04:05"), r.Reason)
		}
	}
	return errors.Join(err, note(p, done))
}

func note(p Paths, add []snapshot.Repaired) error {
	if len(add) == 0 {
		return nil
	}
	var l []snapshot.Repaired
	if b, err := os.ReadFile(p.repairs()); err == nil {
		json.Unmarshal(b, &l)
	}
	b, _ := json.Marshal(append(l, add...))
	return writeFile(p.repairs(), b)
}

func (e *Engine) reportRepairs() {
	b, err := os.ReadFile(e.paths.repairs())
	if err != nil {
		return
	}
	var l []snapshot.Repaired
	json.Unmarshal(b, &l)
	for _, r := range l {
		if r.From.IsZero() {
			e.incident("A damaged settings file could not be restored", r.File+": "+r.Reason, errors.New("no good copy"))
		} else {
			e.incident("A damaged settings file was restored from an automatic copy", r.File+": "+r.From.Local().Format("2006-01-02 15:04:05"), nil)
		}
	}
	e.logIf(os.Remove(e.paths.repairs()))
}

// lockdown lets nothing through, and administration in only from inside. It
// is used when no saved rule file loads, so the firewall never starts open.
const lockdown = `table inet aisense
delete table inet aisense
table inet aisense {
	chain input {
		type filter hook input priority filter; policy drop;
		iifname "lo" accept
		ct state established,related accept
		icmpv6 type { nd-neighbor-solicit, nd-neighbor-advert, nd-router-solicit, nd-router-advert } accept
		udp sport { 67, 547 } udp dport { 68, 546 } accept
		iifname "wan*" drop
		iifname "pppoe*" drop
		tcp dport { %s } accept
	}
	chain forward {
		type filter hook forward priority filter; policy drop;
	}
}
`

// Boot loads the firewall rules before the network comes up.
func Boot(p Paths, run Runner) error {
	rescue.Setup(p.State)
	if err := Repair(p); err != nil {
		trace.Errorf("%v", err)
	}
	err := run("", "nft", "-f", p.Ruleset())
	if err == nil {
		return nil
	}
	log.Printf("WARNING: the saved rules do not load: %v", err)
	s := Snapshots(p)
	for _, n := range s.List() {
		if f, err := s.Get(n); err == nil && f["ruleset.nft"] != nil && run(string(f["ruleset.nft"]), "nft", "-f", "-") == nil {
			return note(p, []snapshot.Repaired{{File: p.Ruleset(), From: snapshot.Time(n), Reason: err2s(err)}})
		}
	}
	port := "22, 8443"
	if b, err := os.ReadFile(p.Config); err == nil {
		if c, err := config.Parse(b); err == nil && c.Web.Port > 0 {
			port = strconv.Itoa(c.Web.Port)
			if s := c.SSHPort(); s != 0 {
				port += ", " + strconv.Itoa(s)
			}
		}
	}
	log.Print("WARNING: no saved rules load, so everything is blocked except administration from inside")
	why := note(p, []snapshot.Repaired{{File: p.Ruleset(), Reason: err.Error()}})
	if err := run(fmt.Sprintf(lockdown, port), "nft", "-f", "-"); err != nil {
		trace.Errorf("not even the rules that block everything load, so WAN stays off: %v", err)
		return errors.Join(why, err, rescue.Close())
	}
	return why
}

func err2s(err error) string {
	if err == nil {
		return "it does not load"
	}
	return err.Error()
}

// Saved is an automatic copy as shown to the admin.
type Saved struct {
	Name    string    `json:"name"`
	Time    time.Time `json:"time"`
	Changes []string  `json:"changes"` // what differs from the copy before it
	Current bool      `json:"current"`
	Damaged bool      `json:"damaged"`
}

// Copies lists the automatic copies, newest first.
func (e *Engine) Copies() []Saved {
	names := e.snaps.List()
	out := make([]Saved, len(names))
	var before map[string][]byte
	for i := len(names) - 1; i >= 0; i-- {
		f, err := e.snaps.Get(names[i])
		out[i] = Saved{Name: names[i], Time: snapshot.Time(names[i]), Changes: []string{}, Damaged: err != nil}
		if err != nil {
			continue
		}
		if before != nil {
			out[i].Changes = changes(before, f)
		}
		before = f
	}
	if b, err := os.ReadFile(e.paths.Config); err == nil && len(names) > 0 {
		f, _ := e.snaps.Get(names[0])
		out[0].Current = string(f["config.json"]) == string(b)
	}
	return out
}

func changes(a, b map[string][]byte) []string {
	out := []string{}
	x, e1 := config.Parse(a["config.json"])
	y, e2 := config.Parse(b["config.json"])
	if e1 == nil && e2 == nil {
		for _, f := range []struct {
			name string
			a, b any
		}{{"Interface", []any{x.Interfaces, x.VLANs, x.Bridges, x.Laggs, x.Tunnels, x.Cards}, []any{y.Interfaces, y.VLANs, y.Bridges, y.Laggs, y.Tunnels, y.Cards}}, {"Routing", x.Routing, y.Routing}, {"SSH", x.SSH, y.SSH}, {"Block lists", x.Blocklists, y.Blocklists}, {"Interface groups", x.Groups, y.Groups}, {"Wi-Fi", x.Wireless, y.Wireless}, {"Rules", x.Rules, y.Rules}, {"Port NAT", x.PortForwards, y.PortForwards}, {"NAT", x.NAT, y.NAT}, {"Alias", x.Aliases, y.Aliases},
			{"DNS", x.DNS, y.DNS}, {"Time", x.Time, y.Time}, {"Bandwidth", x.Shaper, y.Shaper}, {"Wake-on-LAN", x.Wake, y.Wake}, {"Dynamic DNS", x.DDNS, y.DDNS}, {"Authentication servers", x.AuthServers, y.AuthServers}, {"Captive Portal", x.Portal, y.Portal}, {"PPPoE Server", x.PPPoEServer, y.PPPoEServer}, {"High availability", x.HA, y.HA}, {"Schedules", x.Schedules, y.Schedules}, {"Limits", x.Limits, y.Limits}, {"Virtual IPs", x.VirtualIPs, y.VirtualIPs}, {"SNMP", x.SNMP, y.SNMP}, {"UPnP", x.UPnP, y.UPnP}, {"IGMP proxy", x.IGMP, y.IGMP}, {"UPS", x.UPS, y.UPS}, {"Let's Encrypt", x.ACME, y.ACME}, {"Scheduled tasks", x.Cron, y.Cron}, {"Notifications", x.Notify, y.Notify}, {"Backup elsewhere", x.Offbox, y.Offbox}, {"IPsec", x.IPsec, y.IPsec}, {"Logs", x.Logs, y.Logs}, {"Connection table", x.MaxStates, y.MaxStates}, {"Advanced settings", x.Advanced, y.Advanced}, {"Update server", x.UpdateSource, y.UpdateSource}, {"Plugin list", x.PluginCatalog, y.PluginCatalog}, {"OpenVPN", x.OpenVPN, y.OpenVPN}, {"OpenVPN connections", x.OpenVPNClients, y.OpenVPNClients}, {"VPN", x.VPN, y.VPN}, {"DHCP relay", []any{x.Relay, x.Relay6}, []any{y.Relay, y.Relay6}}, {"Auto backup", x.AutoBackup, y.AutoBackup}, {"Service watchdog", x.Watchdog, y.Watchdog}, {"Attack protection", x.Protect, y.Protect}, {"Main account", x.Admin, y.Admin},
			{"General settings", []any{x.Hostname, x.Web, x.LogDefault, x.NoCount}, []any{y.Hostname, y.Web, y.LogDefault, y.NoCount}}} {
			if !reflect.DeepEqual(f.a, f.b) {
				out = append(out, f.name)
			}
		}
	}
	for _, f := range [][2]string{{"users.json", "Users"}, {"assistant.json", "AI assistant"}, {"secrets.cred", "Encryption key"}, {"server.crt", "Web certificate"}} {
		// Copies from before 0.6.0 hold only the configuration.
		if len(a) > 1 && string(a[f[0]]) != string(b[f[0]]) {
			out = append(out, f[1])
		}
	}
	return out
}

// Backup saves a copy now if any settings file changed since the last one.
func (e *Engine) Backup() (bool, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.backup()
}

func (e *Engine) backup() (bool, error) {
	e.checked = time.Now()
	e.snaps.Keep = e.running.AutoBackup.Copies()
	return e.snaps.Take()
}

// BackupIfDue does the same once per interval the admin chose, so a series of
// changes makes one copy.
func (e *Engine) BackupIfDue() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if a := e.running.AutoBackup; a.Disabled || time.Since(e.checked) < a.Every() {
		return
	}
	if saved, err := e.backup(); err != nil {
		trace.Errorf("automatic backup: %v", err)
	} else if saved {
		log.Print("automatic backup: the settings changed, a copy was saved")
	}
}

// NextBackup is when the settings are checked next; zero if turned off.
func (e *Engine) NextBackup() time.Time {
	e.mu.Lock()
	defer e.mu.Unlock()
	if a := e.running.AutoBackup; !a.Disabled {
		return e.checked.Add(a.Every())
	}
	return time.Time{}
}

// Reopen turns WAN on again once the rules are loaded, after a start without any.
func (e *Engine) Reopen() {
	if !rescue.Closed() {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.loaded == "" {
		const what = "No firewall rules can be loaded, so AiSense keeps WAN off"
		if e.lastErr != what { // the page shows it at the top
			e.incident(what, "nft", errors.New("not solved yet"))
		}
		e.lastErr = what
		return
	}
	err := rescue.Open()
	if err == nil {
		err = e.run("", "networkctl", "reload")
	}
	e.lastErr = ""
	e.incident("The firewall rules load again, WAN was turned on", "nft", err)
}
