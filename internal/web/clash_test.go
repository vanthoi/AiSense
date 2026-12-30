package web

import (
	"testing"

	"aisense/internal/config"
	"aisense/internal/sysinfo"
)

func TestClashes(t *testing.T) {
	c := &config.Config{Interfaces: []config.Interface{{ID: "wan", Name: "WAN", Type: "wan", Mode: "dhcp"}, {ID: "lan", Name: "LAN", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}}}
	at := func(a string) sysinfo.Status {
		return sysinfo.Status{Interfaces: []sysinfo.Iface{{ID: "wan", Name: "WAN", Addresses: []string{a, "fe80::1/64"}}}}
	}
	if got := clashes(c, at("192.168.1.5/24")); len(got) != 1 {
		t.Error("same network:", got)
	}
	if got := clashes(c, at("192.168.100.5/24")); len(got) != 0 {
		t.Error("apart:", got)
	}
}
