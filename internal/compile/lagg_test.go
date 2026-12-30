package compile

import (
	"strings"
	"testing"

	"aisense/internal/config"
)

func TestLagg(t *testing.T) {
	c := config.Default([]config.Interface{
		{ID: "wan", Name: "WAN", Device: "wan0", MAC: "02:00:00:00:00:01", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Name: "LAN", Device: "lan0", MAC: "02:00:00:00:00:02", Type: "lan", Mode: "static", Address: "192.168.1.1/24"},
	})
	c.Laggs = []config.Lagg{{ID: "lagg0", Mode: "lacp", Members: []string{"02:00:00:00:00:02", "02:00:00:00:00:03"}}}
	if c.Validate() == nil {
		t.Fatal("a card of an interface cannot be joined")
	}
	c.Interfaces[1].MAC, c.Interfaces[1].Port = "", "lagg0"
	c.VLANs = []config.VLAN{{ID: "vlan1", Card: "lagg0", Tag: 10}}
	c.Interfaces = append(c.Interfaces, config.Interface{ID: "opt1", Name: "Guests", Device: "opt1", Port: "vlan1", Type: "lan", Mode: "static", Address: "192.168.10.1/24"})
	c.Normalize()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	s := Netplan(c)
	for _, want := range []string{"  bonds:\n    \"lan0\":\n      interfaces: [\"port1\", \"port2\"]\n      parameters: {mode: 802.3ad", "link: \"lan0\""} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q\n%s", want, s)
		}
	}
	if m := c.Masters(); m["port1"] != "lan0" || c.Virtual()["lan0"] != "bond 802.3ad" {
		t.Error(m, c.Virtual())
	}
}
