package compile

import (
	"strings"
	"testing"

	"aisense/internal/config"
)

func pair() *config.Config {
	c := &config.Config{Version: 1, Hostname: "a", Admin: config.Admin{User: "admin", PasswordHash: "x"}, Web: config.Web{Port: 8443},
		Interfaces: []config.Interface{
			{ID: "wan", Name: "WAN", Device: "wan0", Type: "wan", Mode: "dhcp"},
			{ID: "lan", Name: "LAN", Device: "lan0", Type: "lan", Mode: "static", Address: "192.168.1.2/24",
				DHCP: config.DHCP{Enabled: true, Start: "192.168.1.100", End: "192.168.1.200", Lease: "1h"}},
			{ID: "opt1", Name: "SYNC", Device: "opt1", Type: "lan", Mode: "static", Address: "10.255.255.1/30"},
		},
		DNS: config.DNS{Upstreams: []string{"9.9.9.9"}},
		HA: config.HA{Enabled: true, Role: "primary", Interface: "opt1", Peer: "10.255.255.2", Password: "long enough",
			Addresses: []config.SharedAddress{{Interface: "lan", Address: "192.168.1.1/24", Group: 2}}},
	}
	c.Normalize()
	return c
}

func TestHighAvailability(t *testing.T) {
	c := pair()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	has := func(text, what string, want bool) {
		t.Helper()
		if strings.Contains(text, what) != want {
			t.Errorf("%q: want %v in:\n%s", what, want, text)
		}
	}
	defer SetInCharge(false)
	SetInCharge(false) // standing by gives no addresses out
	has(Dnsmasq(c), "dhcp-range=set:lan,", false)
	SetInCharge(true)
	has(Dnsmasq(c), "dhcp-range=set:lan,", true)
	has(Dnsmasq(c), "option:router,192.168.1.1", true)
	k := Keepalived(c)
	for _, w := range []string{"priority 200", "nopreempt", "192.168.1.1/24 dev lan0", "vrrp_sync_group"} {
		has(k, w, true)
	}
	has(Conntrackd(c), "IPv4_Destination_Address 10.255.255.2", true)
	for _, bad := range []string{"192.168.1.2/24", "192.168.9.1/24", "192.168.1.1/16"} {
		n := pair()
		n.HA.Addresses[0].Address = bad
		if n.Validate() == nil {
			t.Errorf("shared address %s was accepted", bad)
		}
	}
	c.HA.Enabled = false
	if Keepalived(c) != "" || Conntrackd(c) != "" {
		t.Error("files although HA is off")
	}
}

// Only the machine in charge calls other sites; who calls in is served by both.
func TestStandbyDoesNotCall(t *testing.T) {
	c := pair()
	c.VPN.Sites = []config.Site{{ID: "a", Host: "there.example"}, {ID: "b"}}
	c.IPsec.Tunnels = []config.IPsecTunnel{{ID: "c", Peer: "192.0.2.1"}, {ID: "d"}}
	c.OpenVPNClients = []config.OpenVPNClient{{ID: "e"}}
	s := c.Standby()
	if !s.VPN.Sites[0].Disabled || s.VPN.Sites[1].Disabled || !s.IPsec.Tunnels[0].Disabled || s.IPsec.Tunnels[1].Disabled || !s.OpenVPNClients[0].Disabled {
		t.Errorf("standing by: %+v %+v %+v", s.VPN.Sites, s.IPsec.Tunnels, s.OpenVPNClients)
	}
	if c.VPN.Sites[0].Disabled || c.OpenVPNClients[0].Disabled {
		t.Error("the settings themselves changed")
	}
}

func TestIPsecOfAPairCallsFromTheSharedAddress(t *testing.T) {
	SetInCharge(true)
	defer SetInCharge(false)
	c := &config.Config{
		Interfaces: []config.Interface{
			{ID: "wan", Type: "wan", Mode: "static", Address: "203.0.113.2/24"},
			{ID: "lan", Type: "lan", Mode: "static", Address: "192.168.1.2/24"},
		},
		IPsec: config.IPsec{Tunnels: []config.IPsecTunnel{
			{ID: "a", Peer: "198.51.100.9", PSK: "a-shared-secret", Remote: []string{"10.20.0.0/16"}},
			{ID: "b", PSK: "a-shared-secret", RemoteID: "branch", Remote: []string{"10.30.0.0/16"}},
		}},
	}
	if s := IPsecConf(c, nil); strings.Contains(s, "local_addrs") {
		t.Error("a single machine names no address:", s)
	}
	c.HA = config.HA{Enabled: true, Addresses: []config.SharedAddress{{Interface: "wan", Address: "203.0.113.1/24", Group: 1}}}
	s := IPsecConf(c, nil)
	a, b := strings.Index(s, "t-a {"), strings.Index(s, "t-b {")
	if a < 0 || b < a || !strings.Contains(s[a:b], "local_addrs = 203.0.113.1\n") {
		t.Error("the call does not come from the shared address:", s)
	}
	if strings.Contains(s[b:], "local_addrs") {
		t.Error("who only answers takes calls on any address:", s)
	}
}
