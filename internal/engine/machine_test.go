package engine

import (
	"testing"

	"aisense/internal/config"
	"aisense/internal/nic"
)

func TestNameByMachine(t *testing.T) {
	running := config.Default([]config.Interface{
		{ID: "wan", Name: "WAN", Device: "wan0", Type: "wan", Mode: "dhcp", Port: "vlan1"},
		{ID: "lan", Name: "LAN", Device: "lan0", MAC: "00:00:00:00:00:02", Type: "lan", Mode: "static", Address: "192.168.0.1/24"},
	})
	running.VLANs = []config.VLAN{{ID: "vlan1", Card: "00:00:00:00:00:01", Tag: 10}}
	running.Cards = []config.Card{{Device: "port1", MAC: "00:00:00:00:00:01"}}
	e := &Engine{running: running, Cards: func() ([]nic.Card, error) {
		return []nic.Card{{Name: "enp9s0", System: "enp9s0", MAC: "00:00:00:00:00:03"}}, nil
	}}
	c := running.Clone()
	c.Interfaces = append(c.Interfaces,
		config.Interface{ID: "opt1", Device: "opt1", MAC: "00:00:00:00:00:01", Type: "lan"}, // carries the VLAN of WAN
		config.Interface{ID: "opt2", Device: "opt2", MAC: "00:00:00:00:00:03", Type: "lan"}) // never used
	e.nameByMachine(c)
	for id, want := range map[string]string{"wan": "wan0", "lan": "lan0", "opt1": "port1", "opt2": "enp9s0"} {
		if got := c.Iface(id).Device; got != want {
			t.Errorf("%s is on %s, want %s", id, got, want)
		}
	}
	for _, i := range c.Interfaces[2:] {
		if err := newInterface(i); err != nil {
			t.Error(err)
		}
	}
	// A card named after its role gets the machine's name in another role.
	c.Cards = []config.Card{{Device: "port2", MAC: "00:00:00:00:00:02"}}
	e.Cards = func() ([]nic.Card, error) {
		return []nic.Card{{System: "enp1s0", MAC: "00:00:00:00:00:02"}, {System: "enp9s0", MAC: "00:00:00:00:00:03"}}, nil
	}
	c.Iface("opt2").MAC = "00:00:00:00:00:02"
	e.nameByMachine(c)
	if got := c.Iface("opt2").Device; got != "enp1s0" || c.Cards[0].Device != "enp1s0" {
		t.Errorf("the former LAN card is %s and %s, want enp1s0", got, c.Cards[0].Device)
	}
	// LAN moves to a bridge: the card needs its name for itself.
	lan := c.Iface("lan")
	lan.MAC, lan.Port, lan.Device = "", "bridge0", "enp9s0"
	running.Iface("lan").Device = "enp9s0"
	e.nameByMachine(c)
	if lan.Device != "lan0" {
		t.Errorf("LAN on a bridge is on %s, want lan0", lan.Device)
	}
}
