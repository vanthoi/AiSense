package config

import (
	"strings"
	"testing"
)

func TestOpenVPN(t *testing.T) {
	c := Default([]Interface{{ID: "wan", Name: "WAN", Device: "wan0", MAC: "02:00:00:00:00:01", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Name: "LAN", Device: "lan0", MAC: "02:00:00:00:00:02", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}})
	c.OpenVPN = OpenVPN{Enabled: true, Users: []OpenVPNUser{{ID: "a", Name: "A", Access: "home"}, {ID: "b", Name: "B", Access: "all"}}}
	c.OpenVPN.Complete()
	v := c.OpenVPN
	if err := c.Validate(); err != nil || v.Users[0].IP != "10.78.0.2" || v.Users[1].IP != "10.78.0.3" || v.Users[0].Key == v.Users[1].Key || !strings.Contains(v.TLSKey, "Static key") {
		t.Fatal(err, v.Users)
	}
	before := v.Users[0].Cert
	v.Complete()
	if v.Users[0].Cert != before {
		t.Error("certificates must stay")
	}
	c.OpenVPN.Users[1].IP = "10.78.0.1"
	if c.Validate() == nil {
		t.Error("the address of the server given away")
	}
}
