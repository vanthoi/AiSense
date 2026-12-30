package compile

import (
	"net/netip"
	"strings"
	"testing"

	"aisense/internal/config"
)

func wans() *config.Config {
	c := config.Default([]config.Interface{
		{ID: "wan", Name: "WAN", Device: "wan0", Port: "vlan1", Type: "wan", Mode: "pppoe", PPPoE: config.PPPoE{User: "a", Password: "p"}, IPv6: config.IPv6{Mode: "dhcp"}},
		{ID: "lan", Name: "LAN", Device: "lan0", MAC: "02:00:00:00:00:02", Type: "lan", Mode: "static", Address: "192.168.1.1/24", IPv6: config.IPv6{Mode: "track", From: "wan2", RA: config.RA{Mode: "stateless"}}},
		{ID: "wan2", Name: "WAN2", Device: "wan2", MAC: "02:00:00:00:00:03", Type: "wan", Mode: "dhcp", IPv6: config.IPv6{Mode: "dhcp"}}})
	c.VLANs = []config.VLAN{{ID: "vlan1", Card: "02:00:00:00:00:01", Tag: 10, Priority: 3}}
	rule := func(id, action, dst, gw string, strict bool) config.Rule {
		return config.Rule{ID: id, Enabled: true, Interface: "lan", Action: action, Proto: "any", Src: "any", Dst: dst, Gateway: gw, GatewayStrict: strict}
	}
	c.Rules = []config.Rule{rule("a", "block", "9.9.9.9", "", false), rule("b", "pass", "8.8.8.8", "wan2", true), rule("c", "pass", "any", "", false)}
	c.Normalize()
	return c
}

func TestSeveralWANs(t *testing.T) {
	c := wans()
	rs, err := Nftables(c, func(string) []netip.Prefix { return nil })
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{
		`iifname "wan2" ct direction original ct mark & 0x007f0000 == 0x00000000 ct mark set ct mark & 0xff00ffff | 0x00020000`,
		"chain pick_lan {\n\t\tmeta nfproto ipv4 ip daddr { 9.9.9.9 } accept\n\t\tmeta nfproto ipv4 ip daddr { 8.8.8.8 } meta mark set 0x00820000 accept\n\t}", // nothing after it matters
		`iifname { "lan0" } oifname "pppoe0" meta nfproto ipv6 masquerade`,                                                                                     // its addresses are those of WAN2
	} {
		if !strings.Contains(rs, w) {
			t.Errorf("rules lack %s\n%s", w, rs)
		}
	}
	if strings.Contains(rs, `oifname "wan2" meta nfproto ipv6 masquerade`) {
		t.Error("addresses are hidden on the WAN that gave them")
	}
	if np := Netplan(c); !strings.Contains(np, "\"wan2\":\n      dhcp4: true\n      optional: true\n      dhcp4-overrides:\n        route-metric: 3000\n") {
		t.Error(np)
	}
	d := NetworkdDropIns(c)
	for f, w := range map[string]string{"10-netplan-wan2.network.d/aisense.conf": "[IPv6AcceptRA]\nDHCPv6Client=always\nRouteMetric=3000\n\n[DHCPv6]", "10-netplan-lan0.network.d/aisense.conf": "UplinkInterface=wan2", "10-netplan-wan0.netdev.d/aisense.conf": "[VLAN]\nEgressQOSMaps=0-3 1-3 2-3 3-3 4-3 5-3 6-3 7-3"} {
		if !strings.Contains(d[f], w) {
			t.Errorf("%s: %q", f, d[f])
		}
	}
	if p := PPPoE(c); !strings.HasPrefix(p, "{") || strings.Contains(p, "metric") {
		t.Errorf("one connection is not written as before: %s", p)
	}
	w := c.Iface("wan2")
	w.Mode, w.PPPoE = "pppoe", config.PPPoE{User: "b", Password: "p"}
	if p := PPPoE(c); !strings.HasPrefix(p, "[") || !strings.Contains(p, `"name": "pppoe2"`) || !strings.Contains(p, `"metric": 3000`) {
		t.Error(p)
	}
}

func TestOneWANIsAsBefore(t *testing.T) {
	c := wans()
	c.Interfaces, c.Rules = c.Interfaces[:2], c.Rules[:1]
	c.Interfaces[1].IPv6.From = ""
	if rs, err := Nftables(c, nil); err != nil || strings.Contains(rs, "way_") || strings.Contains(rs, "ct mark") {
		t.Error(err, rs)
	}
}
