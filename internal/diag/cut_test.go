package diag

import (
	"net/netip"
	"testing"
)

func TestCutMatch(t *testing.T) {
	a, p := netip.MustParseAddr, netip.MustParsePrefix
	conn := func(src, dst string, dport uint16, real string) (tuple, tuple) {
		return tuple{src: a(src), dst: a(dst), sport: 50000, dport: dport, proto: 6},
			tuple{src: a(real), dst: a(src), sport: dport, dport: 50000, proto: 6}
	}
	own := []netip.Addr{a("192.168.1.1"), a("203.0.113.1")}
	m := Match{Src: End{Nets: []netip.Prefix{p("192.168.1.0/24")}}, DstPorts: [][2]uint16{{443, 443}}}
	for _, c := range []struct {
		src, dst string
		port     uint16
		real     string
		want     bool
	}{
		{"192.168.1.5", "198.51.100.9", 443, "198.51.100.9", true},
		{"192.168.1.5", "198.51.100.9", 80, "198.51.100.9", false},
		{"192.168.2.5", "198.51.100.9", 443, "198.51.100.9", false},
		{"192.168.1.5", "192.168.1.1", 443, "192.168.1.1", false}, // the firewall itself
		{"192.168.1.5", "203.0.113.1", 443, "192.168.3.3", true},  // forwarded on
	} {
		o, r := conn(c.src, c.dst, c.port, c.real)
		if got := m.matches(o, r, own); got != c.want {
			t.Errorf("%v: got %v", c, got)
		}
	}
}
