package compile

import (
	"strings"
	"testing"

	"aisense/internal/config"
)

// A guest network needs no rule of its own, and never reaches the admin page.
func TestGuestNetwork(t *testing.T) {
	c := cfg()
	c.Interfaces = append(c.Interfaces, config.Interface{ID: "opt9", Name: "GUEST", Device: "opt9", Type: "lan", Mode: "static", Address: "192.168.20.1/24"})
	c.Guests = config.Guests{Zone: "opt9", Made: true, Rate: 4}
	rs, err := Nftables(c, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`iifname "opt9" counter accept comment "guest network"`,
		`iifname "opt9" tcp dport`,
		`iifname "opt9" oifname != {`,
		`update @guest_up { ether saddr`,
		`oifname "opt9" update @guest_down4`,
	} {
		if !strings.Contains(rs, want) {
			t.Errorf("missing %q", want)
		}
	}
	c.Guests.Made = false // a network that was there keeps to its own rules
	if rs, _ := Nftables(c, nil); strings.Contains(rs, `comment "guest network"`) || !strings.Contains(rs, `iifname "opt9" tcp dport`) {
		t.Error("a network that was there is let out, or not limited")
	}
	c.Guests = config.Guests{}
	if rs, _ := Nftables(c, nil); strings.Contains(rs, "guest") {
		t.Error("rules left without a guest network")
	}
}
