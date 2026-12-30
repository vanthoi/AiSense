package config

import "testing"

func TestNAT(t *testing.T) {
	base := Default([]Interface{
		{ID: "wan", Name: "WAN", Device: "a", Type: "wan", Mode: "static", Address: "203.0.113.2/24", Gateway: "203.0.113.1"},
		{ID: "lan", Name: "LAN", Device: "b", Type: "lan", Mode: "static", Address: "192.168.1.1/24"},
	})
	one := OneToOne{ID: "o1", Enabled: true, Interface: "wan", External: "203.0.113.3", Internal: "192.168.1.5"}
	out := Outbound{ID: "r1", Enabled: true, Interface: "wan", Src: "lan:net", Dst: "any", To: "203.0.113.3"}
	for name, f := range map[string]func(*Config){
		"no virtual IP":  func(c *Config) { c.VirtualIPs = nil },
		"LAN interface":  func(c *Config) { c.NAT.OneToOne[0].Interface = "lan" },
		"twice":          func(c *Config) { o := one; o.ID = "o2"; c.NAT.OneToOne = append(c.NAT.OneToOne, o) },
		"IPv6 source":    func(c *Config) { c.NAT.Rules[0].Src = "2001:db8::1" },
		"address and no": func(c *Config) { c.NAT.Rules[0].NoNAT = true },
		"mode":           func(c *Config) { c.NAT.Outbound = "x" },
		"":               func(c *Config) {},
	} {
		c := base.Clone()
		c.VirtualIPs = []VirtualIP{{Interface: "wan", Address: "203.0.113.3/24"}}
		c.NAT = NAT{OneToOne: []OneToOne{one}, Rules: []Outbound{out}}
		f(c)
		if err := c.Validate(); (err == nil) != (name == "") {
			t.Errorf("%s: %v", name, err)
		}
	}
}
