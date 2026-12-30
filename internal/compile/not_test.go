package compile

import (
	"net/netip"
	"testing"

	"aisense/internal/config"
)

func TestEverythingBut(t *testing.T) {
	g := &gen{c: &config.Config{Interfaces: []config.Interface{{ID: "opt1", Device: "d", Mode: "dhcp"}}}, res: func(string) []netip.Prefix { return nil }}
	if m := g.side("daddr", "10.0.0.0/8", true, "pass", config.V4); len(m) != 1 || m[0] != "ip daddr != { 10.0.0.0/8 }" {
		t.Error(m)
	}
	if m := g.side("saddr", "@cams", true, "block", config.V4); len(m) != 1 || m[0] != "ip saddr != @a4_cams" {
		t.Error(m)
	}
	if m := g.side("daddr", "self", true, "pass", config.V4); len(m) != 1 || m[0] != "fib daddr type != local" {
		t.Error(m)
	}
	// An unknown network must not open anything.
	if m := g.side("daddr", "opt1:net", true, "pass", config.V4); len(m) != 0 {
		t.Error(m)
	}
	if m := g.side("daddr", "opt1:net", true, "block", config.V4); len(m) != 1 || m[0] != "" {
		t.Error(m)
	}
}
