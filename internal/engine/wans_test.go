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

// Changing one of two PPPoE lines must not touch the other.
func TestSeveralPPPoE(t *testing.T) {
	e, r, p := start(t)
	add := func(user string) {
		t.Helper()
		c := e.Snapshot().Draft
		w := c.Iface("wan")
		w.Mode, w.PPPoE = "pppoe", config.PPPoE{User: "a", Password: "p"}
		w2 := c.Iface("wan2")
		if w2 == nil {
			c.Interfaces = append(c.Interfaces, config.Interface{ID: "wan2", Name: "WAN2", Device: "wan2", Type: "wan", Mode: "pppoe"})
			w2 = c.Iface("wan2")
		}
		w2.PPPoE = config.PPPoE{User: user, Password: "p"}
		e.mu.Lock()
		e.draft = c
		e.mu.Unlock()
		r.calls = nil
		if err := e.Apply(); err != nil {
			t.Fatal(err)
		}
		if err := e.Confirm(); err != nil {
			t.Fatal(err)
		}
	}
	add("b")
	if b, _ := os.ReadFile(p.PPPoE); !strings.HasPrefix(string(b), "[") || !strings.Contains(string(b), "pppoe2") {
		t.Fatalf("%s", b)
	}
	add("c")
	if !slices.Contains(r.calls, "systemctl reload-or-restart aisense-pppoe") || slices.ContainsFunc(r.calls, func(s string) bool {
		return s == "systemctl restart aisense-pppoe" || s == "systemctl stop aisense-pppoe"
	}) {
		t.Errorf("%v", r.calls)
	}
	r.calls = nil
	if err := e.hangUpOn("wan2"); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p.PPPoE); strings.Contains(string(b), "pppoe2") || !strings.Contains(string(b), "pppoe0") || !slices.Equal(r.calls, []string{"systemctl reload aisense-pppoe"}) {
		t.Errorf("%s %v", b, r.calls)
	}
}

func TestNewInterfaces(t *testing.T) {
	for _, x := range []struct {
		id, dev, typ string
		ok           bool
	}{{"wan2", "wan2", "wan", true}, {"wan9", "wan9", "wan", true}, {"wan10", "wan10", "wan", false}, {"wan2", "eth0", "wan", false}, {"opt1", "opt1", "wan", false}, {"wan3", "wan3", "lan", false}, {"opt1", "opt1", "lan", true}} {
		if got := newInterface(config.Interface{ID: x.id, Device: x.dev, Type: x.typ}); (got == nil) != x.ok {
			t.Errorf("%+v: %v", x, got)
		}
	}
}

// A card pulled out while a change is on trial must not keep the undo from
// bringing back the rest.
func TestUndoWithoutCard(t *testing.T) {
	e, r, _ := start(t)
	e.paths.Networkd = filepath.Join(t.TempDir(), "networkd")
	a, b, two := "00:0c:29:00:00:01", "00:0c:29:00:00:02", "00:0c:29:00:00:03"
	for _, c := range []*config.Config{e.running, e.draft} {
		c.Iface("wan").MAC, c.Iface("lan").MAC = a, b
		w := c.Iface("wan")
		w.Mode, w.PPPoE = "pppoe", config.PPPoE{User: "a", Password: "p"}
		c.Interfaces = append(c.Interfaces, config.Interface{ID: "wan2", Name: "WAN2", Device: "wan2", MAC: two, Type: "wan", Mode: "dhcp"})
	}
	cards := []nic.Card{{Name: "wan0", MAC: a}, {Name: "lan0", MAC: b}, {Name: "wan2", MAC: two}}
	e.Cards = func() ([]nic.Card, error) { return cards, nil }
	e.Links = func() ([]nic.Link, error) { return nil, nil }
	e.CardMAC = func(string) string { return "" }
	e.draft.Interfaces = e.draft.Interfaces[:2]
	e.draft.Iface("wan").Mode, e.draft.Iface("wan").PPPoE = "dhcp", config.PPPoE{}
	if err := e.Apply(); err != nil {
		t.Fatal(err)
	}
	cards = cards[:2]
	r.calls = nil
	if err := e.Rollback(); err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(r.calls, func(s string) bool { return strings.HasSuffix(s, "start aisense-pppoe") }) {
		t.Errorf("PPPoE of the other WAN did not come back: %q", r.calls)
	}
}
