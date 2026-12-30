package config

import (
	"encoding/json"
	"strings"
	"testing"
)

const (
	m1 = "02:00:00:00:00:01"
	m2 = "02:00:00:00:00:02"
	m3 = "02:00:00:00:00:03"
	m4 = "02:00:00:00:00:04"
)

func home() *Config {
	c := Default([]Interface{
		{ID: "wan", Name: "WAN", Device: "wan0", Port: "vlan1", Type: "wan", Mode: "pppoe", PPPoE: PPPoE{User: "u", Password: "p", MTU: 1500}},
		{ID: "lan", Name: "LAN", Device: "lan0", Port: "bridge0", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}})
	c.Admin.User, c.Admin.PasswordHash = "admin", "x"
	c.VLANs = []VLAN{{ID: "vlan1", Card: m1, Tag: 10}}
	c.Bridges = []Bridge{{ID: "bridge0", Members: []string{m2, m3}}}
	c.Normalize()
	return c
}

func TestPorts(t *testing.T) {
	c := home()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if len(c.Cards) != 3 || c.Device(m1) != "port1" || c.Device("vlan1") != "wan0" || c.Device("bridge0") != "lan0" {
		t.Errorf("names: %+v", c.Cards)
	}
	if c.PortMTU(m1) != 1508 || c.PortMTU("vlan1") != 1508 || c.PortMTU(m2) != 0 {
		t.Errorf("MTU: %d %d %d", c.PortMTU(m1), c.PortMTU("vlan1"), c.PortMTU(m2))
	}
	// A card that gets a role gives up its port name; the others keep theirs.
	keep := c.Device(m3)
	c.Interfaces = append(c.Interfaces, Interface{ID: "opt1", Name: "X", Device: "opt1", MAC: m1, Type: "lan", Mode: "static", Address: "10.0.0.1/24"})
	c.Normalize()
	if c.Device(m1) != "opt1" || c.Device(m3) != keep || len(c.Cards) != 2 {
		t.Errorf("names: %+v", c.Cards)
	}
	if err := c.Validate(); err != nil {
		t.Errorf("a card may have a role and carry a VLAN: %v", err)
	}
}

func TestPortsRefused(t *testing.T) {
	wifi := Wireless{MAC: m4, SSID: "x", Password: "12345678", Security: "wpa2", Country: "VN", Band: "2.4", Channel: 6, Width: 20, Standard: 6}
	for want, f := range map[string]func(*Config){
		"must be between 1 and 4094": func(c *Config) { c.VLANs[0].Tag = 4095 },
		"exists twice":               func(c *Config) { c.VLANs = append(c.VLANs, VLAN{ID: "vlan2", Card: strings.ToUpper(m1), Tag: 10}) },
		"already in a bridge":        func(c *Config) { c.Bridges = append(c.Bridges, Bridge{ID: "bridge1", Members: []string{m2}}) },
		"still used by WAN":          func(c *Config) { c.Bridges[0].Members = append(c.Bridges[0].Members, "vlan1") },
		"does not exist":             func(c *Config) { c.VLANs = nil },
		"neither a network card":     func(c *Config) { c.Bridges[0].Members = []string{"bridge0"} },
		"have the same port":         func(c *Config) { c.Interfaces[1].Port = "vlan1" },
		"at least one port":          func(c *Config) { c.Bridges[0].Members = nil },
		"group G: interface":         func(c *Config) { c.Groups = []Group{{ID: "grp1", Name: "G", Members: []string{"nope"}}} },
		"at least one interface":     func(c *Config) { c.Groups = []Group{{ID: "grp1", Name: "G"}} },
		"8 to 63 characters":         func(c *Config) { w := wifi; w.Password = "short"; c.Wireless = []Wireless{w} },
		"unaccented":                 func(c *Config) { w := wifi; w.Password = "m\u1eadt khau dai"; c.Wireless = []Wireless{w} },
		"control characters":         func(c *Config) { w := wifi; w.SSID = "x\nbridge=wan0"; c.Wireless = []Wireless{w} },
		"channel 36 does not":        func(c *Config) { w := wifi; w.Channel = 36; c.Wireless = []Wireless{w} },
		"only with Wi-Fi 6":          func(c *Config) { w := wifi; w.Band, w.Channel = "6", 37; c.Wireless = []Wireless{w} },
		"width of 160":               func(c *Config) { w := wifi; w.Band, w.Channel, w.Width = "5", 36, 160; c.Wireless = []Wireless{w} },
		"cannot be WAN": func(c *Config) {
			w := wifi
			c.Interfaces[0].Port, c.Interfaces[0].MAC = "", m4
			c.Wireless = []Wireless{w}
		},
	} {
		c := home()
		f(c)
		c.Normalize()
		if err := c.Validate(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want %q, got %v", want, err)
		}
	}
	c := home()
	c.Wireless = []Wireless{wifi}
	c.Normalize()
	if err := c.Validate(); err != nil {
		t.Error(err)
	}
}

func TestGroupRules(t *testing.T) {
	c := home()
	c.Groups = []Group{{ID: "grp1", Name: "All", Members: []string{"lan", "wan"}}}
	c.Rules = append(c.Rules, Rule{ID: "g", Enabled: true, Interface: "grp1", Action: "pass", Proto: "tcp", Src: "any", Dst: "grp1:net", DstPort: "22"})
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if b, _ := json.Marshal(c.Warnings()); !strings.Contains(string(b), "whole Internet") {
		t.Errorf("a group with WAN opens it to the Internet: %s", b)
	}
	c.PortForwards = []PortForward{{ID: "p", Enabled: true, Interface: "grp1", Proto: "tcp", Src: "any", Port: "80", Target: "192.168.1.5"}}
	if c.Validate() == nil {
		t.Error("a port forward needs a single interface")
	}
}
