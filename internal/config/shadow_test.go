package config

import (
	"maps"
	"testing"
)

func TestShadowedByNetworkOfInterface(t *testing.T) {
	c := &Config{Interfaces: []Interface{{ID: "lan", Address: "192.168.1.1/24"}}, Rules: []Rule{
		{ID: "all", Enabled: true, Interface: "lan", Action: "pass", Proto: "any", Src: "lan:net", Dst: "any"},
		{ID: "one", Enabled: true, Interface: "lan", Action: "block", Proto: "tcp", Src: "192.168.1.50", Dst: "any", DstPort: "443"},
		{ID: "far", Enabled: true, Interface: "lan", Action: "block", Proto: "tcp", Src: "192.168.2.50", Dst: "any"},
	}}
	if got := c.Shadowed(); !maps.Equal(got, map[string]string{"one": "all"}) {
		t.Fatalf("got %v", got)
	}
}

func TestShadowed(t *testing.T) {
	r := func(id, iface, action, proto, src, dst, port string) Rule {
		return Rule{ID: id, Enabled: true, Interface: iface, Action: action, Proto: proto, Src: src, Dst: dst, DstPort: port}
	}
	c := &Config{Rules: []Rule{
		r("wide", "lan", "pass", "tcp/udp", "10.0.0.0/8", "any", "1-1000"),
		r("narrow", "lan", "block", "tcp", "10.1.2.3", "any", "22,443"),
		r("port", "lan", "block", "tcp", "10.1.2.3", "any", "2000"),
		r("allports", "lan", "block", "tcp", "10.1.2.3", "any", ""),
		r("icmp", "lan", "block", "icmp", "10.1.2.3", "any", ""),
		r("other", "opt1", "block", "tcp", "10.1.2.3", "any", "22"),
		r("alias", "lan", "block", "tcp", "@bad", "any", "22"),
		r("float", Floating, "block", "any", "192.0.2.0/24", "any", ""),
		r("after", "opt1", "pass", "tcp", "192.0.2.7", "any", "80"),
	}}
	want := map[string]string{"narrow": "wide", "after": "float"}
	if got := c.Shadowed(); !maps.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	c.Rules[0].Schedule = "night" // only then, so the narrow one applies otherwise
	if got := c.Shadowed(); got["narrow"] != "" {
		t.Fatalf("shadowed by a scheduled rule: %v", got)
	}
}
