package compile

import (
	"strings"
	"testing"

	"aisense/internal/config"
)

func TestTunnel(t *testing.T) {
	c := config.Default([]config.Interface{
		{ID: "wan", Name: "WAN", Device: "wan0", MAC: "02:00:00:00:00:01", Type: "wan", Mode: "static", Address: "203.0.113.2/24", Gateway: "203.0.113.1"},
		{ID: "lan", Name: "LAN", Device: "lan0", MAC: "02:00:00:00:00:02", Type: "lan", Mode: "static", Address: "192.168.1.1/24"},
	})
	c.Tunnels = []config.Tunnel{{ID: "tunnel1", Kind: "gre", Local: "203.0.113.2", Remote: "203.0.113.9"}}
	c.Interfaces = append(c.Interfaces, config.Interface{ID: "opt1", Name: "Office", Device: "opt1", Port: "tunnel1", Type: "lan", Mode: "static", Address: "10.255.0.1/30"})
	c.Normalize()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if s := Netplan(c); !strings.Contains(s, "  tunnels:\n    \"opt1\":\n      mode: gre\n      local: \"203.0.113.2\"\n      remote: \"203.0.113.9\"\n      mtu: 1476\n") || !strings.Contains(s, "10.255.0.1/30") {
		t.Error(s)
	}
	s, err := Nftables(c, nil)
	if err != nil || !strings.Contains(s, "ip saddr 203.0.113.9 ip daddr 203.0.113.2 meta l4proto 47 counter accept") || !strings.Contains(s, `oifname "opt1" meta nfproto ipv4 tcp flags & (syn | rst) == syn tcp option maxseg size set 1436`) {
		t.Error(err, s)
	}
	c.Tunnels[0].Local = "198.51.100.1"
	if c.Validate() == nil {
		t.Error("an address that is not ours")
	}
}
