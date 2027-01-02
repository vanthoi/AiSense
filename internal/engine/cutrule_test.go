package engine

import (
	"testing"
	"time"

	"aisense/internal/config"
)

func TestRevoked(t *testing.T) {
	pass := config.Rule{ID: "a", Enabled: true, Interface: "lan", Action: "pass", Proto: "tcp", Src: "lan:net", Dst: "any"}
	web := config.PortForward{ID: "f", Enabled: true, Interface: "wan", Proto: "tcp", Port: "80", Target: "192.168.1.5"}
	prev := &config.Config{Rules: []config.Rule{pass}, PortForwards: []config.PortForward{web}}
	prev.VPN.Enabled = true
	prev.VPN.Peers = []config.Peer{{ID: "p", IP: "10.77.0.2", Access: "all"}}
	next := func() *config.Config {
		c := *prev
		c.Rules = []config.Rule{pass}
		c.PortForwards = []config.PortForward{web}
		c.VPN.Peers = []config.Peer{prev.VPN.Peers[0]}
		return &c
	}
	count := func(c *config.Config) [3]int {
		r, f, a := revoked(prev, c, time.Now())
		return [3]int{len(r), len(f), len(a)}
	}
	// Only words and the order change: nothing is taken away.
	c := next()
	c.Rules[0].Description, c.PortForwards[0].Description, c.VPN.Peers[0].Name = "x", "y", "z"
	if n := count(c); n != [3]int{} {
		t.Fatal("renaming revoked", n)
	}
	for what, change := range map[string]func(c *config.Config){
		"off": func(c *config.Config) {
			c.Rules[0].Enabled, c.PortForwards[0].Enabled, c.VPN.Peers[0].Disabled = false, false, true
		},
		"gone": func(c *config.Config) { c.Rules, c.PortForwards, c.VPN.Peers = nil, nil, nil },
		"changed": func(c *config.Config) {
			c.Rules[0].Action, c.PortForwards[0].Target, c.VPN.Peers[0].Access = "block", "192.168.1.6", "home"
		},
	} {
		c := next()
		change(c)
		if n := count(c); n != [3]int{1, 1, 1} {
			t.Error(what, n)
		}
	}
}

func TestForwardMatch(t *testing.T) {
	m, ok := forwardMatch(&config.Config{}, config.PortForward{Proto: "tcp", Port: "8080", TargetPort: "80", Target: "192.168.1.5"})
	if !ok || len(m.Dst.Nets) != 1 || m.DstPorts[0] != [2]uint16{80, 80} {
		t.Fatal(m, ok)
	}
}
