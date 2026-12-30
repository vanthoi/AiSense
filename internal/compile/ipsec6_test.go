package compile

import (
	"strings"
	"testing"

	"aisense/internal/config"
)

func TestIPsecIPv6(t *testing.T) {
	c := config.Default([]config.Interface{{ID: "wan", Name: "WAN", Type: "wan", Device: "eth0", Mode: "dhcp", IPv6: config.IPv6{Mode: "dhcp"}}, {ID: "lan", Name: "LAN", Type: "lan", Device: "eth1", Mode: "static", Address: "192.168.1.1/24"}})
	c.IPsec.Mobile = config.IPsecMobile{Enabled: true, Host: "vpn.example.com", Network: "10.79.0.0/24", Network6: "fd10:79::1/64", Access: "all"}
	c.IPsec.Complete()
	conf := IPsecConf(c, nil)
	for _, want := range []string{"pools = mobile,mobile6\n", "addrs = fd10:79::/112\n", "local_ts = 0.0.0.0/0,::/0\n"} {
		if !strings.Contains(conf, want) {
			t.Error("missing", want)
		}
	}
	s, err := Nftables(c, nil)
	for _, want := range []string{`meta ipsec exists ip6 saddr fd10:79::/64 oifname`, `ip6 saddr fd10:79::/64 masquerade`} {
		if err != nil || !strings.Contains(s, want) {
			t.Error("missing", want, err)
		}
	}
}
