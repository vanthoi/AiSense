package compile

import (
	"strings"
	"testing"

	"aisense/internal/config"
)

func TestLimited(t *testing.T) {
	c := &config.Config{Version: 1, Hostname: "fw", Admin: config.Admin{User: "admin", PasswordHash: "x"}, Web: config.Web{Port: 8443},
		DNS: config.DNS{Upstreams: []string{"1.1.1.1"}},
		Interfaces: []config.Interface{
			{ID: "wan", Device: "eth0", Type: "wan", Mode: "dhcp"},
			{ID: "lan", Device: "eth1", Type: "lan", Mode: "static", Address: "192.168.1.1/24"},
		},
		Rules: []config.Rule{{ID: "r1", Enabled: true, Interface: "lan", Action: "pass", Proto: "any", Src: "lan:net", Dst: "any"}},
		Limited: []config.Limited{
			{ID: "a1", Name: "camera", Enabled: true, Machines: []string{"00:11:22:33:44:55", "192.168.1.9"}, Allow: []string{"example.com", "203.0.113.0/24"}, Ports: "443"},
			{ID: "b2", Name: "tv", Enabled: true, Watch: true, Machines: []string{"192.168.1.10"}, Allow: []string{"cdn.example.com"}},
		}}
	out, err := Nftables(c, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`oifname { "eth0" } ether saddr { 00:11:22:33:44:55 } ct state new jump zl_a1`,
		`ip saddr { 192.168.1.9/32 } ct state new jump zl_a1`,
		"ip daddr @za_a1_4 meta l4proto { tcp, udp } th dport { 443 } return",
		"ip daddr @zd_a1_4 meta l4proto", "set zd_a1_6", "counter drop", "pass:lim_b2:",
	} {
		if !strings.Contains(out, want) {
			t.Error("missing:", want)
		}
	}
	forward := out[strings.Index(out, "chain forward {"):]
	if strings.Index(forward, "jump zl_a1") > strings.Index(forward, "jump if_lan") {
		t.Error("the limit must stand before the rules that let out")
	}
	if strings.Count(out, "counter drop") < 1 || strings.Contains(out[strings.Index(out, "chain zl_b2"):strings.Index(out, "chain zl_b2")+200], "drop") {
		t.Error("watching must not stop anything")
	}
	d := Dnsmasq(c)
	for _, want := range []string{
		"nftset=/example.com/4#inet#aisense#zd_a1_4,6#inet#aisense#zd_a1_6\n",
		// The longer name serves both entries.
		"nftset=/cdn.example.com/4#inet#aisense#zd_a1_4,6#inet#aisense#zd_a1_6,4#inet#aisense#zd_b2_4,6#inet#aisense#zd_b2_6\n",
	} {
		if !strings.Contains(d, want) {
			t.Error("missing:", want, d)
		}
	}
	for _, bad := range []config.Limited{
		{ID: "a", Name: "x", Machines: []string{"nonsense"}},
		{ID: "a", Name: "x", Machines: []string{"192.168.1.9"}, Allow: []string{"a.com/4#inet"}},
		{ID: "a", Name: "x", Machines: []string{"0.0.0.0/0"}},
		{ID: "a b", Name: "x", Machines: []string{"192.168.1.9"}},
	} {
		c.Limited = []config.Limited{bad}
		if c.Validate() == nil {
			t.Error("accepted", bad)
		}
	}
}
