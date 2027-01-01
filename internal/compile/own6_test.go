package compile

import (
	"strings"
	"testing"

	"aisense/internal/config"
)

// The addresses WireGuard makes for itself are not private ones, and have to
// leave by NAT all the same, also where the LAN is translated too.
func TestOwnVPN6LeavesByNAT(t *testing.T) {
	for _, nat := range []bool{false, true} {
		c := config.Default([]config.Interface{
			{ID: "wan", Device: "wan0", Type: "wan", Mode: "dhcp", IPv6: config.IPv6{Mode: "dhcp", NAT: nat}},
			{ID: "lan", Device: "lan0", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}})
		c.VPN.Enabled, c.VPN.PrivateKey, c.VPN.Address, c.VPN.Address6 = true, "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=", "10.77.0.1/24", config.OwnVPN6
		out, err := Nftables(c, nil)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out, `oifname "wan0" ip6 saddr 2001:db8:a153:77::/64 masquerade`) {
			t.Error("no NAT for the VPN, NAT66 of the LAN:", nat)
		}
	}
}
