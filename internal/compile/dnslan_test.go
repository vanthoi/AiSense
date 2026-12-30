package compile

import (
	"strings"
	"testing"

	"aisense/internal/config"
)

// A second LAN without a DHCP server still gets DNS.
func TestDNSOnLANWithoutDHCP(t *testing.T) {
	c := config.Default([]config.Interface{
		{ID: "wan", Name: "WAN", Device: "wan0", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Name: "LAN", Device: "lan0", Type: "lan", Mode: "static", Address: "192.168.1.1/24"},
		{ID: "opt1", Name: "LAN2", Device: "opt1", Type: "lan", Mode: "static", Address: "192.168.0.1/24"},
	})
	out := Dnsmasq(c)
	if !strings.Contains(out, "interface=opt1\n") {
		t.Fatalf("DNS is not served on the second LAN:\n%s", out)
	}
	if strings.Contains(out, "interface=wan0") || strings.Contains(out, "dhcp-range=set:opt1") {
		t.Fatalf("too much is served:\n%s", out)
	}
}
