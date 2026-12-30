package compile

import (
	"strings"
	"testing"

	"aisense/internal/config"
)

func TestUnmanagedCardWithVLAN(t *testing.T) {
	const m = "00:11:22:33:44:77"
	c := config.Default([]config.Interface{{ID: "wan", Name: "WAN", Device: "wan0", MAC: "00:11:22:33:44:55", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Name: "LAN", Device: "lan0", MAC: "00:11:22:33:44:66", Type: "lan", Mode: "static", Address: "192.168.1.1/24"},
		{ID: "opt1", Name: "SFP", Device: "eth2", MAC: m, Type: "lan", Mode: "external"}})
	c.VLANs = []config.VLAN{{ID: "vlan1", Card: m, Tag: 10}}
	c.Interfaces = append(c.Interfaces, config.Interface{ID: "opt2", Name: "V", Device: "eth2.10", Port: "vlan1", Type: "lan", Mode: "static", Address: "192.168.9.1/24"})
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	s := Netplan(c)
	if !strings.Contains(s, "\"eth2\":\n      dhcp4: false") || !strings.Contains(s, "link: \"eth2\"") {
		t.Errorf("the card must be declared, without an address:\n%s", s)
	}
}
