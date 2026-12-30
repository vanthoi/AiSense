package compile

import (
	"strings"
	"testing"

	"aisense/internal/config"
)

func TestVPN(t *testing.T) {
	c := cfg()
	if s := ruleset(t, c, nil); strings.Contains(s, "vpn") || VPN(c, nil) != nil {
		t.Error("traces of a VPN that is off")
	}
	c.VPN = config.VPN{Enabled: true, Port: 443, Peers: []config.Peer{
		{ID: "a", Name: "a", Access: "home"}, {ID: "b", Name: "b", Access: "all", Admin: true}, {ID: "c", Name: "c", Access: "all", Disabled: true}}}
	c.VPN.Complete()
	s := ruleset(t, c, nil)
	for _, want := range []string{
		`iifname { "wan0" } udp dport 443 counter accept comment "vpn"`,
		`iifname "vpn0" ip saddr { 10.77.0.2 } oifname { "lan0" } counter accept`,
		`iifname "vpn0" ip saddr { 10.77.0.3 } oifname { "lan0", "wan0" } counter accept`,
		`iifname "vpn0" ip saddr { 10.77.0.3 } tcp dport { 22, 8443 } counter accept`,
		`oifname "vpn0" meta nfproto ipv4 tcp flags & (syn | rst) == syn tcp option maxseg size set 1380`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(s, "10.77.0.4") || len(VPN(c, nil).Peers) != 2 {
		t.Error("a device that is turned off may still connect")
	}
	if !strings.Contains(Dnsmasq(c), "interface=vpn0\n") {
		t.Error("no DNS for the VPN")
	}
	home, _ := VPNClient(c, c.VPN.Peers[0], "a.example.com", nil)
	all, _ := VPNClient(c, c.VPN.Peers[1], "1.2.3.4", nil)
	if !strings.Contains(home, "AllowedIPs = 10.77.0.1/32, 192.168.1.0/24\nEndpoint = a.example.com:443\n") || strings.Contains(home, "DNS") {
		t.Error(home)
	}
	if !strings.Contains(all, "AllowedIPs = 0.0.0.0/0, ::/0\n") || !strings.Contains(all, "DNS = 10.77.0.1\n") {
		t.Error(all)
	}
	if _, err := VPNClient(c, c.VPN.Peers[0], "", nil); err == nil {
		t.Error("settings without an address to connect to")
	}
}
