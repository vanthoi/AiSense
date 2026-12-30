package config

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// Every part the assistant may change has an example, and every example passes.
func TestExamples(t *testing.T) {
	base := func() *Config {
		c := Default([]Interface{
			{ID: "wan", Name: "WAN", Device: "wan0", MAC: "00:0c:29:00:00:01", Type: "wan", Mode: "dhcp"},
			{ID: "lan", Name: "LAN", Device: "lan0", MAC: "00:0c:29:00:00:02", Type: "lan", Mode: "static", Address: "192.168.1.1/24"},
			{ID: "opt1", Name: "OPT1", Device: "opt1", MAC: "00:0c:29:00:00:03", Type: "lan", Mode: "static", Address: "10.255.255.1/30"},
		})
		for k, m := range []string{"00:0c:29:00:00:09", "00:0c:29:00:00:0a", "00:0c:29:00:00:0b"} {
			c.Cards = append(c.Cards, Card{MAC: m, Device: []string{"port1", "port2", "port3"}[k]})
		}
		return c
	}
	if err := base().Validate(); err != nil {
		t.Fatal(err)
	}
	for _, s := range append(slices.Clone(Assistable), "notify/telegram", "notify/webhook") {
		if s == "openvpn_clients" { // a new one needs a pasted profile with its keys
			continue
		}
		o, ok := Examples[s]
		if !ok {
			t.Error("no example:", s)
			continue
		}
		o.Op = "set_setting"
		c := base()
		n, err := c.ApplyOps([]Operation{o})
		if err != nil {
			t.Errorf("%s: %v", s, err)
		} else if len(Diff(c, n)) == 0 && s != "relay6" && s != "ipsec" {
			t.Errorf("%s: the example changes nothing", s)
		}
		if _, err := Shape(strings.SplitN(s, "/", 2)[0]); err != nil {
			t.Error(err)
		}
	}
}

// Entries inside what is set get an ID that passes, every time, and so does a
// secret that has a form of its own.
func TestNewEntries(t *testing.T) {
	c := Default([]Interface{
		{ID: "wan", Name: "WAN", Device: "wan0", MAC: "00:0c:29:00:00:01", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Name: "LAN", Device: "lan0", MAC: "00:0c:29:00:00:02", Type: "lan", Mode: "static", Address: "192.168.1.1/24"},
	})
	for _, o := range []Operation{
		{Path: "openvpn", Value: `{"enabled":true,"address":"10.9.0.1/24","port":1194,"users":[{"name":"a","access":"home"},{"name":"b","access":"home"}]}`},
		{Path: "ipsec/tunnels/-", Value: `{"name":"office","peer":"203.0.113.9","local":["192.168.1.0/24"],"remote":["10.20.0.0/24"]}`, Secrets: []string{"psk"}},
		{Path: "vpn", Value: `{"enabled":true,"address":"10.8.0.1/24","port":51820,"peers":[{"name":"p","ip":"10.8.0.2","access":"home"}]}`},
		{Path: "ipsec/mobile/users/-", Value: `{"name":"me"}`, Secrets: []string{"password"}},
		{Path: "notify/telegram", Value: `{"enabled":true,"chat":"123456789"}`, Secrets: []string{"token"}},
	} {
		o.Op = "set_setting"
		for range 40 {
			n, err := c.ApplyOps([]Operation{o})
			if err != nil {
				t.Fatalf("%s: %v", o.Path, err)
			}
			for _, ch := range Diff(c, n) {
				if strings.Contains(ch.New, "to-be-typed") {
					t.Fatalf("the placeholder shows: %s", ch.New)
				}
			}
		}
	}
}

// The assistant is told what goes into every field, not only what kind it is.
func TestEveryFieldDescribed(t *testing.T) {
	var walk func(path string, v any)
	walk = func(path string, v any) {
		switch v := v.(type) {
		case map[string]any:
			for k, x := range v {
				walk(path+"."+k, x)
			}
		case []any:
			walk(path, v[0])
		case string:
			if !strings.Contains(v, ": ") && !strings.Contains(v, "leave it out") {
				t.Errorf("%s has no description", path)
			}
		}
	}
	for _, s := range Assistable {
		x, err := Shape(s)
		if err != nil {
			t.Fatal(err)
		}
		walk(s, x)
	}
}

// A rule that blocks, proposed either way, stands before the rule that lets all
// through; one that passes, or is asked to the bottom, stays last.
func TestProposedRulePlace(t *testing.T) {
	c := Default([]Interface{
		{ID: "wan", Name: "WAN", Device: "wan0", MAC: "00:0c:29:00:00:01", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Name: "LAN", Device: "lan0", MAC: "00:0c:29:00:00:02", Type: "lan", Mode: "static", Address: "192.168.1.1/24"},
	})
	block := Rule{Enabled: true, Interface: "lan", Action: "block", Proto: "icmp", Src: "lan:net", Dst: "any", Description: "new"}
	pass := block
	pass.Action = "pass"
	value := func(r Rule) string { b, _ := json.Marshal(r); return string(b) }
	for _, x := range []struct {
		op    Operation
		first bool
	}{
		{Operation{Op: "add_rule", Rule: &block}, true},
		{Operation{Op: "add_rule", Rule: &pass}, false},
		{Operation{Op: "add_rule", Rule: &block, Position: "bottom"}, false},
		{Operation{Op: "set_setting", Path: "rules/-", Value: value(block)}, true},
		{Operation{Op: "set_setting", Path: "rules/-", Value: value(pass)}, false},
	} {
		if x.op.Rule != nil {
			r := *x.op.Rule
			x.op.Rule = &r
		}
		n, err := c.ApplyOps([]Operation{x.op})
		if err != nil {
			t.Fatal(err)
		}
		if got := n.Rules[0].Description == "new"; got != x.first {
			t.Errorf("%s %s %q: first = %v", x.op.Op, value(n.Rules[0]), x.op.Position, got)
		}
	}
}
