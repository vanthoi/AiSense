package compile

import (
	"strings"
	"testing"

	"aisense/internal/config"
)

func TestDHCPOfItsOwn(t *testing.T) {
	c := &config.Config{Interfaces: []config.Interface{{ID: "lan", Type: "lan", Device: "lan0", Mode: "static", Address: "192.168.1.1/24",
		DHCP: config.DHCP{Enabled: true, Start: "192.168.1.100", End: "192.168.1.200", Lease: "12h"}}}}
	s := Dnsmasq(c)
	if !strings.Contains(s, "option:router,192.168.1.1\n") || !strings.Contains(s, "option:dns-server,192.168.1.1\n") || strings.Contains(s, "option:domain-name") {
		t.Error("by itself:", s)
	}
	d := &c.Interfaces[0].DHCP
	d.Gateway, d.DNS, d.Domain = "192.168.1.254", []string{"192.168.1.5", "1.1.1.1"}, "office.lan"
	s = Dnsmasq(c)
	for _, want := range []string{"option:router,192.168.1.254", "option:dns-server,192.168.1.5,1.1.1.1", "option:domain-name,office.lan"} {
		if !strings.Contains(s, want+"\n") {
			t.Error("missing", want, "in", s)
		}
	}
}
