package compile

import (
	"strings"
	"testing"

	"aisense/internal/config"
)

func TestOpenVPNIPv6(t *testing.T) {
	c := config.Default([]config.Interface{{ID: "wan", Name: "WAN", Type: "wan", Device: "eth0", Mode: "dhcp"}, {ID: "lan", Name: "LAN", Type: "lan", Device: "eth1", Mode: "static", Address: "192.168.1.1/24"}})
	c.OpenVPN = config.OpenVPN{Enabled: true, Address: "10.78.0.1/24", Address6: "fd10:78::1/64", Host6: "six.example.com",
		Users: []config.OpenVPNUser{{ID: "a", Name: "a", IP: "10.78.0.2", Access: "all"},
			{ID: "b", Name: "b", IP: "10.78.0.3", Access: "all", Family: "ipv4"},
			{ID: "d", Name: "d", IP: "10.78.0.4", Access: "all", Family: "ipv6only", Via: "ipv6"}}}
	c.OpenVPN.Complete()
	conf, users := OpenVPNServer(c, "/x", nil)
	for _, want := range []string{"server-ipv6 fd10:78::/64\n", "proto udp6\n"} {
		if !strings.Contains(conf, want) {
			t.Error("missing", want)
		}
	}
	if !strings.Contains(users["a"], "ifconfig-ipv6-push fd10:78::2/64 fd10:78::1\n") || !strings.Contains(users["a"], `redirect-gateway def1 ipv6`) {
		t.Error(users["a"])
	}
	if !strings.Contains(users["b"], "push-remove ifconfig-ipv6") || strings.Contains(users["b"], "def1 ipv6") {
		t.Error(users["b"])
	}
	p, err := OpenVPNProfile(c, c.OpenVPN.Users[2], "203.0.113.5")
	if err != nil || !strings.Contains(p, "proto udp6\nremote six.example.com 1194\n") {
		t.Error(err, p[:200])
	}
	s, err := Nftables(c, nil)
	for _, want := range []string{`ip saddr { 10.78.0.4 } counter reject`, `ip6 saddr { fd10:78::2, fd10:78::4 }`} {
		if err != nil || !strings.Contains(s, want) {
			t.Error("missing", want, err)
		}
	}
}
