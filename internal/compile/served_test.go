package compile

import (
	"strings"
	"testing"

	"aisense/internal/config"
)

func TestServedOpensAndCloses(t *testing.T) {
	c := config.Default([]config.Interface{{ID: "wan", Name: "WAN", Type: "wan", Device: "eth0", Mode: "dhcp"}, {ID: "lan", Name: "LAN", Type: "lan", Device: "eth1", Mode: "static", Address: "192.168.1.1/24"}})
	c.Interfaces[1].DHCP = config.DHCP{Enabled: true, Start: "192.168.1.10", End: "192.168.1.20", Lease: "12h"}
	c.Time.Serve = true
	rules := func() string {
		s, err := Nftables(c, nil)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	s := rules()
	for _, want := range []string{`th dport 53 counter accept comment "dns of dhcp"`, `udp dport 123 counter accept comment "time server"`} {
		if !strings.Contains(s, want) {
			t.Errorf("no %s", want)
		}
	}
	c.Interfaces[1].DHCP.DNS, c.Time.Serve = []string{"1.1.1.1"}, false
	if s := rules(); strings.Contains(s, "dns of dhcp") || strings.Contains(s, "time server") {
		t.Error("still open after it was switched off")
	}
}
