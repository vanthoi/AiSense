package compile

import (
	"strings"
	"testing"

	"aisense/internal/config"
)

// Refused machines and "known only" reach dnsmasq, for that LAN alone.
func TestDHCPRefuse(t *testing.T) {
	c := config.Default([]config.Interface{{ID: "wan", Name: "WAN", Device: "wan0", MAC: "00:11:22:33:44:55", Type: "wan", Mode: "dhcp"}, {ID: "lan", Name: "LAN", Device: "lan0", MAC: "00:11:22:33:44:66", Type: "lan", Mode: "static", Address: "192.168.1.1/24",
		DHCP: config.DHCP{Enabled: true, Start: "192.168.1.100", End: "192.168.1.200", Lease: "12h", KnownOnly: true, Enforce: true, Blocked: []string{"AA:BB:CC:00:00:01"}, BlockedIPs: []string{"192.168.1.66"},
			Static: []config.StaticLease{{MAC: "02:00:00:00:00:09", IP: "192.168.1.9"}}}}})
	n, err := Nftables(c, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`iifname "lan0" ip saddr { 192.168.1.66 } counter drop`, `iifname "lan0" ether saddr { aa:bb:cc:00:00:01 } counter drop`, `iifname "lan0" ether saddr != { 02:00:00:00:00:09 } counter drop`} {
		if !strings.Contains(n, want) {
			t.Errorf("no %q", want)
		}
	}
	if in := n[strings.Index(n, "chain machines_input"):strings.Index(n, "chain machines_forward")]; strings.Contains(in, "!=") {
		t.Errorf("unknown machines must still reach the firewall: %s", in)
	}
	s := Dnsmasq(c)
	for _, want := range []string{"dhcp-ignore=tag:lan0,tag:!known", "dhcp-mac=set:lan-no,aa:bb:cc:00:00:01", "dhcp-ignore=tag:lan0,tag:lan-no"} {
		if !strings.Contains(s, want+"\n") {
			t.Errorf("no %q in\n%s", want, s)
		}
	}
}
