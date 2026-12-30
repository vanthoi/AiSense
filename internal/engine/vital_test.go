package engine

import (
	"net/netip"
	"testing"

	"aisense/internal/config"
)

// Whatever asks for it, what the line depends on is never blocked.
func TestVital(t *testing.T) {
	old := lines
	defer func() { lines = old }()
	lines = func(*config.Config) ([]string, []string) {
		return []string{"203.0.113.7/24", "192.168.1.1/24", "2001:db8:1:2::1/64"}, []string{"203.0.113.1", "", "fe80::1%wan0"}
	}
	c := &config.Config{}
	c.DNS.Upstreams = []string{"9.9.9.9", "1.1.1.1#one.one.one.one"}
	for _, s := range []string{"203.0.113.7", "203.0.113.1", "9.9.9.9", "1.1.1.1", "192.168.1.1", "2001:db8:1:2::1"} {
		a := netip.MustParseAddr(s)
		if vital(c, netip.PrefixFrom(a, a.BitLen())) == "" {
			t.Error(s, "could be blocked")
		}
	}
	// A whole /64 that holds the firewall's own address.
	if vital(c, netip.MustParsePrefix("2001:db8:1:2::/64")) == "" {
		t.Error("the own network could be blocked")
	}
	if what := vital(c, netip.MustParsePrefix("198.51.100.5/32")); what != "" {
		t.Error("an outsider is kept:", what)
	}
}
