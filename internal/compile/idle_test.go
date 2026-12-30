package compile

import (
	"strings"
	"testing"

	"aisense/internal/config"
)

func TestIdleCards(t *testing.T) {
	c := &config.Config{Interfaces: []config.Interface{
		{ID: "wan", Device: "wan0", Type: "wan", Mode: "dhcp"},
		{ID: "mgmt", Device: "mgmt0", Type: "mgmt", Mode: "external"},
		{ID: "wan2", Device: "wan1", Type: "wan", Mode: "external", Disabled: true},
		{ID: "opt1", Device: "opt1", Type: "lan", Mode: "external"},
		{ID: "opt2", Device: "opt2", Type: "lan", Mode: "external", Disabled: true},
	}}
	s := IdleCards(c)
	if !strings.Contains(s, "Name=!mgmt0 opt1\n") || !strings.Contains(s, "DHCP=no") {
		t.Fatal(s)
	}
	// Switched on, address or not: up. Switched off: down.
	if u := UpCards(c); !strings.Contains(u, "Name=opt1\n") || !strings.Contains(u, "ActivationPolicy=up") {
		t.Fatal(u)
	}
}
