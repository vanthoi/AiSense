package compile

import (
	"strings"
	"testing"

	"aisense/internal/config"
)

func TestFloating(t *testing.T) {
	c := config.Default([]config.Interface{
		{ID: "wan", Name: "WAN", Device: "a", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Name: "LAN", Device: "b", Type: "lan", Mode: "static", Address: "192.168.1.1/24"},
	})
	c.Rules = append(c.Rules,
		config.Rule{ID: "f1", Enabled: true, Interface: config.Floating, Ifaces: []string{"lan"}, Action: "block", Proto: "any", Src: "any", Dst: "192.0.2.1"},
		config.Rule{ID: "f2", Enabled: true, Interface: config.Floating, Out: true, Action: "block", Proto: "tcp", Src: "self", Dst: "any", DstPort: "25"})
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	s, err := Nftables(c, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"jump float_in", "jump float_out", `iifname { "b" } meta nfproto ipv4 ip daddr { 192.0.2.1 } counter drop comment "r:f1"`,
		`fib saddr type local meta l4proto tcp th dport { 25 } counter drop comment "r:f2"`, "ct state new jump float_out"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %s\n%s", want, s)
		}
	}
	c.Rules[0].Out = true
	if c.Validate() == nil {
		t.Error("a direction on an interface rule")
	}
}
