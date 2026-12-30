package config

import "testing"

func TestPickNetworks(t *testing.T) {
	c := &Config{Interfaces: []Interface{{Address: "10.77.0.1/16"}}, Routing: Routing{Static: []StaticRoute{{Network: "10.78.0.0/24"}, {Network: "0.0.0.0/0"}}}}
	c.VPN.Enabled, c.OpenVPN.Enabled, c.IPsec.Mobile.Enabled = true, true, true
	c.PickNetworks()
	if c.VPN.Address != "10.79.0.1/24" {
		t.Error("WireGuard", c.VPN.Address)
	}
	if c.OpenVPN.Address != "10.80.0.1/24" || c.IPsec.Mobile.Network != "10.81.0.0/24" {
		t.Error("they collide", c.VPN.Address, c.OpenVPN.Address, c.IPsec.Mobile.Network)
	}
	c.PickNetworks()
	if c.VPN.Address != "10.79.0.1/24" || c.OpenVPN.Address != "10.80.0.1/24" {
		t.Error("a chosen network moved", c.VPN.Address, c.OpenVPN.Address)
	}
	// One that is off and empty gives up a network somebody else took.
	o := &Config{Interfaces: []Interface{{Address: "10.78.0.1/24"}}}
	o.OpenVPN.Address = "10.78.0.1/24"
	o.PickNetworks()
	if o.OpenVPN.Address != "" {
		t.Error("kept", o.OpenVPN.Address)
	}
}
