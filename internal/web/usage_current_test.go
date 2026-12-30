package web

import (
	"net/netip"
	"testing"
)

func TestCurrentAddress(t *testing.T) {
	const mac = "00:11:22:33:44:55"
	nets := []netip.Prefix{netip.MustParsePrefix("192.168.0.0/24"), netip.MustParsePrefix("2001:db8:2::/64")}
	ips := []string{"192.168.1.9", "192.168.0.9", "2001:db8:2::9", "2001:db8:1::9"}
	if v4, v6 := current(mac, ips, map[string]string{"192.168.0.9": mac}, nets); v4 != "192.168.0.9" || v6 != "2001:db8:2::9" {
		t.Error(v4, v6)
	}
	if v4, v6 := current(mac, []string{"192.168.1.9", "192.168.1.8"}, nil, nets); v4 != "192.168.1.8" || v6 != "" {
		t.Error("an old subnet is all there is:", v4, v6)
	}
}
