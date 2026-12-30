package config

import (
	"strings"
	"testing"
)

func multi() *Config {
	c := Default([]Interface{{ID: "wan", Name: "WAN", Device: "wan0", Type: "wan", Mode: "dhcp"}, {ID: "lan", Name: "LAN", Device: "lan0", Type: "lan", Mode: "static", Address: "192.168.1.1/24"},
		{ID: "wan2", Name: "WAN2", Device: "wan2", Type: "wan", Mode: "pppoe", PPPoE: PPPoE{User: "u", Password: "p"}}})
	c.Routing.Groups = []GatewayGroup{{ID: "gw1", Name: "Both", Members: []GroupMember{{WAN: "wan", Tier: 1}, {WAN: "wan2", Tier: 2}}}}
	return c
}

func TestRouting(t *testing.T) {
	if c := multi(); c.Validate() != nil || c.Iface("wan2").L3() != "pppoe2" || c.Iface("wan").Metric() != 0 || c.Iface("wan2").Metric() != 3000 {
		t.Fatal(c.Validate())
	}
	for want, change := range map[string]func(*Config){
		"cannot have the ID":    func(c *Config) { c.Interfaces[2].ID = "isp" },
		"is kept for a WAN":     func(c *Config) { c.Interfaces[2].Type, c.Interfaces[2].Mode = "lan", "dhcp" },
		"invalid or duplicated": func(c *Config) { c.Interfaces[1].Device = "pppoe2" },
		"no WAN or gateway":     func(c *Config) { c.Rules[0].Gateway = "gw2" },
		"must be used":          func(c *Config) { c.Rules[0].GatewayStrict = true },
		"from a local network":  func(c *Config) { c.Rules[0].Gateway, c.Rules[0].Interface = "wan2", "wan" },
		"tier":                  func(c *Config) { c.Routing.Groups[0].Members[0].Tier = 0 },
		"there twice":           func(c *Config) { c.Routing.Groups[0].Members[0].WAN = "wan2" },
		"address to monitor":    func(c *Config) { c.Interfaces[0].Health.Monitor = []string{"127.0.0.1"} },
		"cannot be a dest":      func(c *Config) { c.Routing.Static = []StaticRoute{{ID: "a", Network: "0.0.0.0/0", Via: "wan"}} },
		"inside that network":   func(c *Config) { c.Routing.Static = []StaticRoute{{ID: "a", Network: "10.0.0.0/8", Via: "10.0.0.1"}} },
		"neither a WAN":         func(c *Config) { c.Routing.Static = []StaticRoute{{ID: "a", Network: "10.0.0.0/8", Via: "lan"}} },
		"follows the prefix of ": func(c *Config) {
			c.Interfaces[0].IPv6.Mode = "dhcp"
			c.Interfaces[1].IPv6 = IPv6{Mode: "track", From: "wan2"}
		},
	} {
		c := multi()
		change(c)
		if err := c.Validate(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
}

func TestForgetWANs(t *testing.T) {
	c := multi()
	c.Routing.Default = "wan2"
	c.Routing.Static = []StaticRoute{{ID: "a", Network: "10.0.0.0/8", Via: "wan2"}, {ID: "b", Network: "10.0.0.0/8", Via: "192.168.1.9"}}
	c.Rules = append(c.Rules, Rule{ID: "s", Interface: "lan", Action: "pass", Proto: "any", Src: "any", Dst: "any", Gateway: "wan2", GatewayStrict: true}, Rule{ID: "l", Interface: "lan", Action: "pass", Proto: "any", Src: "any", Dst: "any", Gateway: "wan2"})
	one := Default(multi().Interfaces[:2])
	n, _ := c.MoveTo(one)
	if err := n.Validate(); err != nil {
		t.Fatal(err)
	}
	if r := n.Routing; r.Default != "" || len(r.Static) != 1 || len(r.Groups) != 1 || len(r.Groups[0].Members) != 1 || len(n.Rules) != 2 || n.Rules[1].ID != "l" || n.Rules[1].Gateway != "" {
		t.Errorf("%+v %+v", r, n.Rules)
	}
}

func TestVLANPriority(t *testing.T) {
	c := multi()
	c.VLANs = []VLAN{{ID: "vlan1", Card: "02:00:00:00:00:09", Tag: 10, Priority: 8}}
	c.Normalize()
	if err := c.Validate(); err == nil || !strings.Contains(err.Error(), "priority") {
		t.Error(err)
	}
}
