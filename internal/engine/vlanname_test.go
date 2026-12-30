package engine

import (
	"testing"

	"aisense/internal/config"
)

// A new VLAN is named as pfSense names it; one that runs keeps its name.
func TestVLANDeviceName(t *testing.T) {
	const mac = "00:11:22:33:44:55"
	e := &Engine{running: &config.Config{
		Cards:      []config.Card{{Device: "enp5s0f0", MAC: mac}},
		VLANs:      []config.VLAN{{ID: "vlan1", Card: mac, Tag: 10}},
		Interfaces: []config.Interface{{ID: "wan", Device: "wan0", Port: "vlan1"}},
	}}
	c := e.running.Clone()
	c.VLANs = append(c.VLANs, config.VLAN{ID: "vlan2", Card: mac, Tag: 20})
	c.Interfaces = append(c.Interfaces, config.Interface{ID: "opt1", Device: "opt1", Port: "vlan2"})
	c.Laggs = []config.Lagg{{ID: "lagg0", Members: []string{mac}, Mode: "failover"}}
	c.VLANs = append(c.VLANs, config.VLAN{ID: "vlan3", Card: "lagg0", Tag: 30})
	c.Interfaces = append(c.Interfaces, config.Interface{ID: "opt2", Device: "opt2", Port: "vlan3"})
	e.nameByMachine(c)
	if c.Interfaces[2].Device != "lagg0.30" {
		t.Errorf("%q", c.Interfaces[2].Device)
	}
	if c.Interfaces[0].Device != "wan0" || c.Interfaces[1].Device != "enp5s0f0.20" {
		t.Errorf("%q %q", c.Interfaces[0].Device, c.Interfaces[1].Device)
	}
}
