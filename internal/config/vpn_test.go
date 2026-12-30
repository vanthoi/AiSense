package config

import (
	"bytes"
	"testing"

	"aisense/internal/secret"
)

func vpnConfig(n int) *Config {
	c := Default([]Interface{
		{ID: "wan", Name: "WAN", Device: "wan0", Type: "wan", Mode: "pppoe", PPPoE: PPPoE{User: "u", Password: "p"}},
		{ID: "lan", Name: "LAN", Device: "lan0", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}})
	c.VPN = VPN{Enabled: true}
	for i := range n {
		c.VPN.Peers = append(c.VPN.Peers, Peer{ID: NewID(), Name: string(rune('a' + i)), Access: "home"})
	}
	return c
}

func TestVPNComplete(t *testing.T) {
	c := vpnConfig(3)
	c.VPN.Complete()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if c.VPNMTU() != 1412 {
		t.Errorf("MTU %d does not fit PPPoE", c.VPNMTU())
	}
	// What the page sends back has no keys; they must not change.
	was := c.Clone()
	c.VPN.HideSecrets()
	c.VPN.KeepSecrets(&was.VPN)
	c.VPN.Complete()
	if !c.Equal(was) {
		t.Error("keys or addresses changed")
	}
	// A freed address is used again, and a new network moves everyone.
	c.VPN.Peers = append(c.VPN.Peers[1:], Peer{ID: "new", Name: "new", Access: "all"})
	c.VPN.Complete()
	if ip := c.VPN.Peer("new").IP; ip != "10.77.0.2" {
		t.Errorf("got %s", ip)
	}
	c.VPN.Address = "10.5.0.1/29"
	c.VPN.Complete()
	if err := c.Validate(); err != nil || c.VPN.Peers[0].IP != "10.5.0.2" {
		t.Error(err, c.VPN.Peers[0].IP)
	}
	// Off and empty means a fresh start.
	c.VPN.Enabled, c.VPN.Peers = false, nil
	if c.VPN.Complete(); c.VPN.PrivateKey != "" || c.Validate() != nil {
		t.Error("the key was kept")
	}
}

func TestVPNFull(t *testing.T) {
	c := vpnConfig(6) // a /29 has room for five devices
	c.VPN.Address = "10.5.0.1/29"
	c.VPN.Complete()
	if c.Validate() == nil {
		t.Error("too many devices accepted")
	}
	c.VPN.Peers = c.VPN.Peers[:5]
	if err := c.Validate(); err != nil {
		t.Error(err)
	}
}

func TestVPNKeysAreSealed(t *testing.T) {
	defer secret.Use(nil)
	secret.Use(bytes.Repeat([]byte{1}, 32))
	c := vpnConfig(1)
	c.VPN.Complete()
	s := c.Seal()
	for _, k := range s.VPN.secrets() {
		if !secret.Sealed(*k) {
			t.Error("a key is readable")
		}
	}
	other := s.Clone()
	if s.Unseal(); !s.Equal(c) {
		t.Error("the keys did not come back")
	}
	// On another machine the firewall still starts, without the VPN.
	secret.Use(bytes.Repeat([]byte{2}, 32))
	if other.Unseal(); !other.Locked() || other.PPPoELocked() == false || other.Validate() != nil {
		t.Error("keys of another machine are not handled")
	}
}
