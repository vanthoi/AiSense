package compile

import (
	"strings"
	"testing"

	"aisense/internal/config"
)

// A modem or SFP module on its own port is reached by translating towards it.
func TestOutboundNATOnLAN(t *testing.T) {
	c := config.Default([]config.Interface{
		{ID: "wan", Name: "WAN", Device: "wan0", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Name: "LAN", Device: "lan0", Type: "lan", Mode: "static", Address: "192.168.0.1/24"},
		{ID: "opt4", Name: "SFP1", Device: "opt4", Type: "lan", Mode: "static", Address: "192.168.100.2/24"},
	})
	c.NAT = config.NAT{Outbound: "hybrid", Rules: []config.Outbound{{ID: "n1", Enabled: true, Interface: "opt4", Src: "lan:net", Dst: "any"}}}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	s := ruleset(t, c, nil)
	if !strings.Contains(s, `oifname "opt4" meta nfproto ipv4 ip saddr { 192.168.0.0/24 } masquerade comment "n:n1"`) || !strings.Contains(s, `oifname "wan0" meta nfproto ipv4 masquerade`) {
		t.Errorf("translation towards SFP1 or WAN is missing:\n%s", s)
	}
}
