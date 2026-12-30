package engine

import (
	"net/netip"
	"strings"
	"testing"

	"aisense/internal/config"
)

func TestFreeAddresses(t *testing.T) {
	lan := func(id, name, addr string) config.Interface {
		return config.Interface{ID: id, Name: name, Device: id, Type: "lan", Mode: "static", Address: addr}
	}
	old := &config.Config{Interfaces: []config.Interface{{ID: "wan", Name: "WAN", Device: "wan0", Type: "wan", Mode: "dhcp"}, lan("lan", "LAN", "192.168.1.1/24"), lan("opt1", "LAN2", "192.168.0.1/24")}}
	e := &Engine{res: func(d string) []netip.Prefix {
		if d == "wan0" {
			return []netip.Prefix{netip.MustParsePrefix("10.0.0.2/24")}
		}
		return nil
	}, Holder: func(_ string, ip netip.Addr) string {
		if ip.String() == "192.168.7.1" {
			return "02:00:00:00:00:09"
		}
		return ""
	}}
	for addr, want := range map[string]string{
		"192.168.1.1/24": "", "192.168.5.1/24": "",
		"192.168.0.2/24": "LAN2 already uses it", "10.0.0.1/24": "WAN already uses it",
		"192.168.7.1/24": "the device 02:00:00:00:00:09",
	} {
		next := old.Clone()
		next.Interfaces[1].Address = addr
		err := e.freeAddresses(next, old)
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%s: %v", addr, err)
		}
	}
}
