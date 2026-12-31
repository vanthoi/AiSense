package engine

import (
	"encoding/json"
	"errors"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"aisense/internal/config"
)

type rec struct {
	sync.Mutex
	loaded string // last ruleset loaded without -c
	calls  []string
	fail   string // fail commands starting with this
}

func (r *rec) run(stdin, name string, args ...string) error {
	r.Lock()
	defer r.Unlock()
	cmd := name + " " + strings.Join(args, " ")
	r.calls = append(r.calls, cmd)
	if r.fail != "" && strings.HasPrefix(cmd, r.fail) {
		r.fail = ""
		return errors.New("boom")
	}
	if cmd == "nft -f -" {
		r.loaded = stdin
	}
	return nil
}

func (r *rec) has(s string) bool {
	r.Lock()
	defer r.Unlock()
	return strings.Contains(r.loaded, s)
}

func start(t *testing.T) (*Engine, *rec, Paths) {
	d := t.TempDir()
	p := Paths{filepath.Join(d, "config.json"), d, filepath.Join(d, "dnsmasq"), filepath.Join(d, "netplan"), filepath.Join(d, "peer"), filepath.Join(d, "resolved.conf"), filepath.Join(d, "networkd"), filepath.Join(d, "wifi"), filepath.Join(d, "ssh"), "", "", "", "", "", "", ""}
	c := config.Default([]config.Interface{
		{ID: "wan", Device: "wan0", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Device: "lan0", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}})
	b, _ := json.Marshal(c)
	os.WriteFile(p.Config, b, 0o600)
	r := &rec{}
	e, err := New(p, r.run, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Start(); err != nil {
		t.Fatal(err)
	}
	return e, r, p
}

func addRule(t *testing.T, e *Engine) {
	t.Helper()
	err := e.ApplyOps([]config.Operation{{Op: "add_rule", Rule: &config.Rule{ID: "new1", Enabled: true, Interface: "lan", Action: "block", Proto: "any", Src: "any", Dst: "9.9.9.9"}}})
	if err != nil {
		t.Fatal(err)
	}
}

func onDisk(p Paths) bool { b, _ := os.ReadFile(p.Config); return strings.Contains(string(b), "new1") }

func TestApplyConfirm(t *testing.T) {
	e, r, p := start(t)
	addRule(t, e)
	if r.has("r:new1") {
		t.Fatal("draft reached the kernel before Apply")
	}
	if err := e.Apply(); err != nil {
		t.Fatal(err)
	}
	if !r.has("r:new1") || onDisk(p) {
		t.Fatal("trial must be live but not persisted")
	}
	if err := e.Apply(); !errors.Is(err, ErrPending) {
		t.Fatal(err)
	}
	if err := e.Confirm(); err != nil {
		t.Fatal(err)
	}
	if !onDisk(p) || e.Snapshot().Dirty || len(e.Copies()) != 1 {
		t.Fatal("confirm did not persist")
	}
	if err := e.LoadHistory("../config"); err == nil {
		t.Fatal("path traversal accepted")
	}
}

func TestAutoRollback(t *testing.T) {
	e, r, p := start(t)
	e.Timeout = 30 * time.Millisecond
	addRule(t, e)
	if err := e.Apply(); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 200 && e.Snapshot().Pending; i++ {
		time.Sleep(5 * time.Millisecond)
	}
	if s := e.Snapshot(); r.has("r:new1") || onDisk(p) || s.Pending || !s.Dirty {
		t.Fatal("no rollback, or the draft was lost")
	}
}

func TestServiceFailureRestores(t *testing.T) {
	e, r, _ := start(t)
	s := e.Snapshot()
	s.Draft.DNS.Upstreams = []string{"8.8.8.8"}
	s.Draft.Rules = nil
	if err := e.SetDraft(s.Draft, s.Rev); err != nil {
		t.Fatal(err)
	}
	r.fail = "systemctl"
	if err := e.Apply(); err == nil {
		t.Fatal("want error")
	}
	if !r.has("counter accept comment \"r:") || e.Snapshot().Pending {
		t.Fatal("previous rules not restored")
	}
}

func TestDraftGuards(t *testing.T) {
	e, _, _ := start(t)
	s := e.Snapshot()
	c := s.Draft.Clone()
	c.Admin.PasswordHash = "evil"
	if err := e.SetDraft(c, s.Rev); err != nil {
		t.Fatal(err)
	}
	if e.Admin().PasswordHash == "evil" {
		t.Fatal("password changed through the draft")
	}
	if err := e.SetDraft(s.Draft, s.Rev); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	c = e.Snapshot().Draft
	c.Interfaces[0].Device = "eth9"
	if err := e.SetDraft(c, e.Snapshot().Rev); err == nil {
		t.Fatal("card reassignment accepted")
	}
}

// Seen on a real VM: applying a LAN address change took every card down.
func TestLostAddressRestores(t *testing.T) {
	e, r, p := start(t)
	addrs := map[string]string{"wan0": "203.0.113.2/24", "lan0": "192.168.1.1/24"}
	e.res = func(d string) []netip.Prefix {
		if addrs[d] == "" {
			return nil
		}
		return []netip.Prefix{netip.MustParsePrefix(addrs[d])}
	}
	e.AddrWait = 0
	broken := true
	e.run = func(in, name string, args ...string) error {
		if name == "systemd-run" {
			b, _ := os.ReadFile(p.Netplan)
			addrs["lan0"] = "192.168.1.1/24"
			if strings.Contains(string(b), "192.168.7.1/24") {
				addrs["lan0"] = "192.168.7.1/24"
			}
			addrs["wan0"] = "203.0.113.2/24"
			if broken {
				addrs["wan0"] = ""
			}
			broken = false
		}
		return r.run(in, name, args...)
	}
	s := e.Snapshot()
	s.Draft.Iface("lan").Address = "192.168.7.1/24"
	if err := e.SetDraft(s.Draft, s.Rev); err != nil {
		t.Fatal(err)
	}
	if err := e.Apply(); err == nil || !strings.Contains(err.Error(), "wan0") || !strings.Contains(err.Error(), "was restored") {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p.Netplan); !strings.Contains(string(b), "192.168.1.1/24") || e.Snapshot().Pending {
		t.Fatal("old network config not restored")
	}
	if err := e.Apply(); err != nil || addrs["lan0"] != "192.168.7.1/24" {
		t.Fatal(err, addrs)
	}
}

func TestPPPoE(t *testing.T) {
	e, r, p := start(t)
	s := e.Snapshot()
	w := s.Draft.Iface("wan")
	w.Mode, w.PPPoE = "pppoe", config.PPPoE{User: "u@isp", Password: `s3c"ret`}
	if err := e.SetDraft(s.Draft, s.Rev); err != nil {
		t.Fatal(err)
	}
	s = e.Snapshot()
	if s.Draft.Iface("wan").PPPoE.Password != "" {
		t.Fatal("PPPoE password sent to the browser")
	}
	s.Draft.Hostname = "fw" // saving the blanked copy must keep the password
	if err := e.SetDraft(s.Draft, s.Rev); err != nil {
		t.Fatal(err)
	}
	if err := e.Apply(); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p.PPPoE)
	if !strings.Contains(string(b), `"password": "s3c\"ret"`) || !r.has(`oifname "pppoe0" meta nfproto ipv4 masquerade`) || r.has(`iifname "wan0"`) {
		t.Fatal(string(b))
	}
	if err := e.Rollback(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p.PPPoE); !os.IsNotExist(err) || !r.has(`oifname "wan0"`) {
		t.Fatal("PPPoE not removed by rollback")
	}
}

// The browser never gets the password, so what it sends back has none. That
// must not wipe it, also while WAN uses DHCP and the account is only kept.
func TestUnusedPPPoEKeepsPassword(t *testing.T) {
	e, _, _ := start(t)
	save := func(f func(*config.Interface)) {
		t.Helper()
		s := e.Snapshot()
		f(s.Draft.Iface("wan"))
		if err := e.SetDraft(s.Draft, s.Rev); err != nil {
			t.Fatal(err)
		}
	}
	save(func(w *config.Interface) { w.Mode, w.PPPoE = "pppoe", config.PPPoE{User: "u", Password: "secret"} })
	save(func(w *config.Interface) { w.Mode = "dhcp" })
	save(func(w *config.Interface) { w.Name = "Internet" })
	if e.draft.Iface("wan").PPPoE.Password != "secret" {
		t.Fatal("the password of the unused account was lost")
	}
	save(func(w *config.Interface) { w.Mode = "pppoe" })
	save(func(w *config.Interface) { w.Mode, w.PPPoE = "dhcp", config.PPPoE{} })
	if e.draft.Iface("wan").PPPoE.Password != "" {
		t.Fatal("a deleted account must be gone, password included")
	}
}

func TestExtendTrial(t *testing.T) {
	e, _, _ := start(t)
	if e.Extend() == nil {
		t.Fatal("nothing to extend")
	}
	e.Timeout = 300 * time.Millisecond
	addRule(t, e)
	if err := e.Apply(); err != nil {
		t.Fatal(err)
	}
	if err := e.Extend(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(400 * time.Millisecond) // past the first time
	if !e.Snapshot().Pending {
		t.Fatal("undone although more time was given")
	}
	for i := 0; i < 200 && e.Snapshot().Pending; i++ {
		time.Sleep(5 * time.Millisecond)
	}
	if e.Snapshot().Pending {
		t.Fatal("never went back")
	}
}
