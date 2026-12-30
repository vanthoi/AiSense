package ddns

import (
	"net/netip"
	"testing"

	"aisense/internal/config"
)

func TestPublic6(t *testing.T) {
	u := New()
	u.card = func(string) []netip.Prefix {
		return []netip.Prefix{netip.MustParsePrefix("192.168.0.1/24"), netip.MustParsePrefix("fe80::1/64"), netip.MustParsePrefix("fd00::1/64"), netip.MustParsePrefix("2001:db8:1:2::1/64")}
	}
	for suffix, want := range map[string]string{"": "2001:db8:1:2::1", "::10": "2001:db8:1:2::10", "::a:b:c:d": "2001:db8:1:2:a:b:c:d"} {
		if a, err := u.public6("lan0", suffix); err != nil || a.String() != want {
			t.Errorf("%q: %v %v", suffix, a, err)
		}
	}
	u.card = func(string) []netip.Prefix { return nil }
	if _, err := u.public6("lan0", ""); err == nil {
		t.Error("an address out of nothing")
	}
}

func TestSeen(t *testing.T) {
	u := New()
	at := "203.0.113.5/32"
	u.card = func(string) []netip.Prefix { return []netip.Prefix{netip.MustParsePrefix(at)} }
	c := &config.Config{Interfaces: []config.Interface{{ID: "wan", Type: "wan", Device: "eth0"}}}
	empty := u.seen(c)
	c.DDNS = []config.DynDNS{{ID: "a", Interface: "wan", Host: "home.example.com"}}
	added := u.seen(c)
	at = "203.0.113.9/32"
	if empty == added || added == u.seen(c) {
		t.Fatal("a new name or a new address is not noticed")
	}
}
