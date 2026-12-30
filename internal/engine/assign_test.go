package engine

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"aisense/internal/config"
	"aisense/internal/nic"
)

func TestAssign(t *testing.T) {
	e, r, _ := start(t)
	dir := filepath.Join(t.TempDir(), "networkd")
	e.paths.Networkd = dir
	a, b, spare := "00:0c:29:00:00:01", "00:0c:29:00:00:02", "00:0c:29:00:00:03"
	for _, c := range []*config.Config{e.running, e.draft} {
		c.Iface("wan").MAC, c.Iface("lan").MAC = a, b
	}
	names := map[string]string{a: "wan0", b: "lan0", spare: "ens9"}
	e.CardMAC = func(dev string) string { return "" }
	e.Cards = func() (l []nic.Card, _ error) {
		for mac, n := range names {
			l = append(l, nic.Card{Name: n, MAC: mac})
		}
		return
	}
	// The kernel: follows renames, and refuses a name that is taken.
	e.run = func(in, name string, args ...string) error {
		if len(args) == 6 && args[4] == "name" {
			for mac, n := range names {
				if n == args[5] {
					t.Errorf("name %s is taken", n)
				}
				if n == args[3] {
					defer func() { names[mac] = args[5] }()
				}
			}
		}
		return r.run(in, name, args...)
	}
	set := func(f func(c *config.Config)) error {
		s := e.Snapshot()
		c := s.Draft.Clone()
		f(c)
		if err := e.SetDraft(c, s.Rev); err != nil {
			return err
		}
		r.calls = nil
		return e.Apply()
	}
	links := func() string {
		l, _ := filepath.Glob(filepath.Join(dir, "*.link"))
		s := ""
		for _, f := range l {
			b, _ := os.ReadFile(f)
			s += filepath.Base(f) + string(b)
		}
		return s
	}
	swap := func(c *config.Config) {
		c.Iface("wan").MAC, c.Iface("lan").MAC = c.Iface("lan").MAC, c.Iface("wan").MAC
	}
	if err := set(swap); err != nil {
		t.Fatal(err)
	}
	if names[a] != "lan0" || names[b] != "wan0" {
		t.Fatalf("not swapped: %v", names)
	}
	if !slices.ContainsFunc(r.calls, func(s string) bool { return strings.Contains(s, "networkctl reconfigure") }) {
		t.Errorf("%q", r.calls)
	}
	if off, on := slices.Index(r.calls, "systemctl stop dnsmasq"), slices.Index(r.calls, "systemctl restart dnsmasq"); off < 0 || on < off || off > slices.IndexFunc(r.calls, func(s string) bool { return strings.Contains(s, " name ") }) {
		t.Errorf("DHCP while cards move: %q", r.calls)
	}
	if strings.Contains(links(), a) {
		t.Error("names for the next boot were changed before confirming")
	}
	if err := e.Rollback(); err != nil || names[a] != "wan0" || names[b] != "lan0" {
		t.Fatalf("rollback: %v %v", err, names)
	}
	// WAN moves to the spare card: the old one must give up the name.
	if err := set(func(c *config.Config) { *c = *e.running.Clone(); c.Iface("wan").MAC = spare }); err != nil {
		t.Fatal(err)
	}
	if names[spare] != "wan0" || !strings.HasPrefix(names[a], "free") {
		t.Fatalf("%v", names)
	}
	if err := e.Confirm(); err != nil {
		t.Fatal(err)
	}
	if l := links(); !strings.Contains(l, spare) || strings.Contains(l, a) {
		t.Error(l)
	}
	// The freed card becomes a new LAN, then goes away again.
	opt := config.Interface{ID: "opt1", Name: "Guests", Device: "opt1", MAC: a, Type: "lan", Mode: "static", Address: "192.168.77.1/24"}
	if err := set(func(c *config.Config) { c.Interfaces = append(c.Interfaces, opt) }); err != nil {
		t.Fatal(err)
	}
	e.Confirm()
	if names[a] != "opt1" || !strings.Contains(links(), "10-aisense-opt1.link") {
		t.Errorf("%v", names)
	}
	if err := set(func(c *config.Config) { c.Interfaces = c.Interfaces[:len(c.Interfaces)-1] }); err != nil {
		t.Fatal(err)
	}
	e.Confirm()
	if !slices.Contains(r.calls, "ip link set dev opt1 down") || strings.Contains(links(), "opt1") {
		t.Errorf("removed interface: %q", r.calls)
	}
	// A power cut before the names were stored: start puts them right.
	names[spare], names[b] = "lan0", "wan0"
	if err := e.Start(); err != nil || names[spare] != "wan0" || names[b] != "lan0" {
		t.Errorf("start: %v %v", err, names)
	}
	for what, f := range map[string]func(c *config.Config){
		"unknown card": func(c *config.Config) { c.Iface("wan").MAC = "00:0c:29:00:00:99" },
		"same card":    func(c *config.Config) { c.Iface("wan").MAC = b },
		"other kind":   func(c *config.Config) { c.Iface("wan").Type = "lan" },
		"odd name":     func(c *config.Config) { o := opt; o.ID, o.Device = "x1", "x1"; c.Interfaces = append(c.Interfaces, o) },
	} {
		if err := set(f); err == nil {
			t.Errorf("%s: accepted", what)
			e.Rollback()
		}
	}
}
