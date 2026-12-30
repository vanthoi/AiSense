package config

import (
	"strings"
	"testing"
)

func base() *Config {
	return Default([]Interface{
		{ID: "wan", Name: "WAN", Device: "wan0", MAC: "02:00:00:00:00:01", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Name: "LAN", Device: "lan0", MAC: "02:00:00:00:00:02", Type: "lan", Mode: "static", Address: "192.168.1.1/24",
			DHCP: DHCP{Enabled: true, Start: "192.168.1.100", End: "192.168.1.200", Lease: "12h"}},
	})
}

func TestValidateRejects(t *testing.T) {
	if err := base().Validate(); err != nil {
		t.Fatal(err)
	}
	rule := Rule{ID: "a1", Enabled: true, Interface: "lan", Action: "pass", Proto: "tcp", Src: "any", Dst: "any"}
	cases := map[string]func(c *Config){
		"injection in device": func(c *Config) { c.Interfaces[0].Device = `x" accept #` },
		"injection in src":    func(c *Config) { r := rule; r.Src = "1.1.1.1 } accept"; c.Rules = append(c.Rules, r) },
		"injection in port":   func(c *Config) { r := rule; r.DstPort = "80 accept"; c.Rules = append(c.Rules, r) },
		"newline in lease":    func(c *Config) { c.Interfaces[1].DHCP.Lease = "12h\nserver=1.2.3.4" },
		"newline description": func(c *Config) { r := rule; r.Description = "a\nb"; c.Rules = append(c.Rules, r) },
		"unknown alias":       func(c *Config) { r := rule; r.Src = "@nope"; c.Rules = append(c.Rules, r) },
		"mixed families":      func(c *Config) { r := rule; r.Src, r.Dst = "1.1.1.1", "2001:db8::1"; c.Rules = append(c.Rules, r) },
		"port on icmp":        func(c *Config) { r := rule; r.Proto, r.DstPort = "icmp", "80"; c.Rules = append(c.Rules, r) },
		"duplicate mac":       func(c *Config) { c.Interfaces[1].MAC = strings.ToUpper(c.Interfaces[0].MAC) },
		"same device twice":   func(c *Config) { c.Interfaces[1].Device = "wan0" },
		"only one interface":  func(c *Config) { c.Interfaces = c.Interfaces[:1]; c.Rules = nil },
		"dhcp outside subnet": func(c *Config) { c.Interfaces[1].DHCP.End = "192.168.2.5" },
		"dhcp server on wan":  func(c *Config) { c.Interfaces[0].DHCP.Enabled = true },
		"pppoe on lan": func(c *Config) {
			c.Interfaces[1].Mode, c.Interfaces[1].PPPoE = "pppoe", PPPoE{User: "a", Password: "b"}
		},
		"pppoe newline": func(c *Config) {
			c.Interfaces[0].Mode, c.Interfaces[0].PPPoE = "pppoe", PPPoE{User: "a\nplugin x", Password: "b"}
		},
		"pppoe no password":   func(c *Config) { c.Interfaces[0].Mode, c.Interfaces[0].PPPoE = "pppoe", PPPoE{User: "a"} },
		"reversed port range": func(c *Config) { r := rule; r.DstPort = "90-80"; c.Rules = append(c.Rules, r) },
		"zoned dns upstream":  func(c *Config) { c.DNS.Upstreams = []string{"fe80::1%eth0"} },
		"zoned gateway":       func(c *Config) { c.Interfaces[0].Gateway = "fe80::1%a\nb" },
		"static lease newline": func(c *Config) {
			c.Interfaces[1].DHCP.Static = []StaticLease{{"02:00:00:00:00:09", "192.168.1.5", "a\nb"}}
		},
	}
	for name, f := range cases {
		c := base()
		f(c)
		if c.Validate() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestApplyOps(t *testing.T) {
	c := base()
	ops := []Operation{
		{Op: "set_alias", Alias: &Alias{Name: "bad", Type: "address", Values: []string{"203.0.113.9"}}},
		{Op: "add_rule", Position: "top", Rule: &Rule{Enabled: true, Interface: "lan", Action: "block", Proto: "any", Src: "any", Dst: "@bad"}},
	}
	n, err := c.ApplyOps(ops)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Rules) != 1 || len(c.Aliases) != 0 {
		t.Error("original was modified")
	}
	if len(n.Rules) != 2 || n.Rules[0].Action != "block" || n.Rules[0].ID == "" {
		t.Errorf("rules: %+v", n.Rules)
	}
	if ops[1].Rule.ID != n.Rules[0].ID {
		t.Error("rule ID not fixed at proposal time")
	}
	if _, err := n.ApplyOps([]Operation{{Op: "delete_alias", ID: "bad"}}); err == nil {
		t.Error("deleting an alias in use must fail")
	}
	if _, err := c.ApplyOps([]Operation{{Op: "delete_rule", ID: "zz"}}); err == nil {
		t.Error("deleting an unknown rule must fail")
	}
}

func TestWarnings(t *testing.T) {
	c := base()
	if w := c.Warnings(); len(w) != 0 {
		t.Fatal(w)
	}
	c.Rules = append(c.Rules, Rule{ID: "a1", Enabled: true, Interface: "wan", Action: "pass", Proto: "any", Src: "any", Dst: "any"})
	c.Web.WANAdmin = true
	if w := c.Warnings(); len(w) != 2 {
		t.Fatal(w)
	}
}
