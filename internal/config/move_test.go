package config

import "testing"

// What speaks of a card the new machine does not have is left out or turned
// off; it must not make the whole backup unusable.
func TestMoveToFewerCards(t *testing.T) {
	old := base()
	old.Interfaces = append(old.Interfaces,
		Interface{ID: "opt1", Name: "Guests", Device: "opt1", MAC: "02:00:00:00:00:03", Type: "lan", Mode: "static", Address: "192.168.5.1/24"},
		Interface{ID: "wan2", Name: "WAN2", Device: "wan2", MAC: "02:00:00:00:00:04", Type: "wan", Mode: "dhcp"})
	old.PPPoEServer = PPPoEServer{Enabled: true, Interface: "opt1", Address: "10.64.0.1/24", Auth: []string{"pap"}}
	old.Portal = Portal{Enabled: true, Interfaces: []string{"opt1"}, Accept: true, Hours: 8}
	old.UPnP = UPnP{IGD: true, WAN: "wan2", Interfaces: []string{"lan", "opt1"}}
	old.IGMP = IGMP{Enabled: true, Upstream: "wan2", Downstream: []string{"lan"}}
	old.Wake = []WakeHost{{Interface: "opt1", MAC: "02:00:00:00:00:09"}, {Interface: "lan", MAC: "02:00:00:00:00:0a"}}
	old.Shaper = []Shaping{{Interface: "wan2", Down: 100}}
	old.DDNS = []DynDNS{{ID: "d1", Interface: "wan2", Provider: "duckdns", Host: "home.duckdns.org", Password: "token"}}
	old.VirtualIPs = []VirtualIP{{Interface: "wan2", Address: "203.0.113.7/32"}}
	old.Normalize()
	if err := old.Validate(); err != nil {
		t.Fatal(err)
	}

	n, notes := old.MoveTo(base())
	if err := n.Validate(); err != nil {
		t.Fatal(err)
	}
	if n.PPPoEServer.Enabled || n.Portal.Enabled || n.UPnP.Enabled() == false && len(notes) == 0 || n.IGMP.Enabled {
		t.Error("kept without its card:", n.PPPoEServer, n.Portal, n.UPnP, n.IGMP)
	}
	if len(n.Wake) != 1 || len(n.Shaper) != 0 || len(n.DDNS) != 0 || len(n.VirtualIPs) != 0 || len(notes) < 6 {
		t.Error("left out:", n.Wake, n.Shaper, n.DDNS, n.VirtualIPs, notes)
	}
	if n.PPPoEServer.Address != "10.64.0.1/24" {
		t.Error("its settings must stay for turning it on again")
	}
}
