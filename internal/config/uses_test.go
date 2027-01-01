package config

import (
	"strings"
	"testing"
)

// A clash names the feature that holds the address, and one the machine already
// has does not stop later changes.
func TestClashNamesTheFeature(t *testing.T) {
	was := base()
	now := base()
	now.VPN.Enabled, now.VPN.Address = true, "10.77.0.1/24"
	now.VirtualIPs = []VirtualIP{{Interface: "lan", Address: "192.168.1.5/24"}}
	if err := NewOverlap(now, was); err != nil {
		t.Fatal("a virtual IP inside its network is no clash:", err)
	}
	now.PPPoEServer.Enabled, now.PPPoEServer.Address = true, "10.77.0.9/24"
	err := NewOverlap(now, was)
	if err == nil || !strings.Contains(err.Error(), "WireGuard") || !strings.Contains(err.Error(), "PPPoE server") {
		t.Fatal(err)
	}
	if err := NewOverlap(now, was, now); err != nil {
		t.Fatal("what runs already is let through:", err)
	}
}
