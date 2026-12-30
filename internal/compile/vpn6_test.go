package compile

import (
	"net/netip"
	"strings"
	"testing"

	"aisense/internal/config"
)

func TestVPNIPv6(t *testing.T) {
	c := config.Default([]config.Interface{{ID: "wan", Name: "WAN", Type: "wan", Device: "eth0", Mode: "dhcp"}, {ID: "lan", Name: "LAN", Type: "lan", Device: "eth1", Mode: "static", Address: "192.168.1.1/24"}})
	c.VPN = config.VPN{Enabled: true, Address: "10.77.0.1/24", Address6: "fd10:77::1/64", Peers: []config.Peer{
		{ID: "a", Name: "phone", Access: "all", Admin: true},
		{ID: "b", Name: "laptop", Access: "home", IP6: "fd10:77::99"},
	}}
	c.VPN.Complete()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	d := VPN(c, nil)
	if d.Address6.String() != "fd10:77::1/64" || d.Peers[0].Nets[1].String() != "fd10:77::2/128" || d.Peers[1].Nets[1].String() != "fd10:77::99/128" {
		t.Fatalf("%+v", d)
	}
	text, err := VPNClient(c, c.VPN.Peers[1], "2001:db8::5", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Address = 10.77.0.3/32, fd10:77::99/128\n", "fd10:77::1/128", "Endpoint = [2001:db8::5]:51820\n"} {
		if !strings.Contains(text, want) {
			t.Errorf("no %q in\n%s", want, text)
		}
	}
	for family, want := range map[string]string{
		"ipv4": "Address = 10.77.0.2/32\n",
		"ipv6": "Address = fd10:77::2/128\nDNS = fd10:77::1\n",
	} {
		c.VPN.Peers[0].Family = family
		text, err := VPNClient(c, c.VPN.Peers[0], "203.0.113.5", nil)
		if family == "ipv6" && !strings.Contains(text, "AllowedIPs = ::/1, 8000::/1\n") {
			t.Error("IPv4 would be cut off:\n" + text)
		}
		if err != nil || !strings.Contains(text, want) || len(VPN(c, nil).Peers[0].Nets) != 1 {
			t.Errorf("%s: %v\n%s", family, err, text)
		}
	}
	c.VPN.Peers[0].Family = "ipv6only"
	if text, err := VPNClient(c, c.VPN.Peers[0], "203.0.113.5", nil); err != nil || !strings.Contains(text, "Address = fd10:77::2/128\n") || !strings.Contains(text, "AllowedIPs = ::/0\n") || len(VPN(c, nil).Peers[0].Nets) != 1 {
		t.Errorf("IPv4 is not cut off: %v\n%s", err, text)
	}
	c.VPN.Peers[0].Family = ""
	c.VPN.Host6, c.VPN.Peers[0].Via = "six.example.com", "ipv6"
	if text, err := VPNClient(c, c.VPN.Peers[0], "203.0.113.5", nil); err != nil || !strings.Contains(text, "Endpoint = six.example.com:51820\n") {
		t.Errorf("%v\n%s", err, text)
	}
	c.VPN.Host6 = ""
	if err := c.Validate(); err != nil {
		t.Error("no name is allowed, WAN has the address:", err)
	}
	c.VPN.Peers[0].Via = ""
	// Without an IPv6 network nothing changes.
	c.VPN.Address6, c.VPN.Peers[1].IP6 = "", ""
	if d := VPN(c, nil); len(d.Peers[0].Nets) != 1 || d.Address6.IsValid() {
		t.Fatalf("%+v", d)
	}
	// A part of what the provider gives, never the one the LAN has.
	c.Interfaces[0].IPv6.Mode = "dhcp"
	c.Interfaces[1].IPv6 = config.IPv6{Mode: "track"}
	c.VPN.Address6 = config.VPNFromWAN
	// The length is what was really given, not what was asked for.
	old := delegated
	defer func() { delegated = old }()
	delegated = func() []netip.Prefix {
		return refused("20010db8000012000000000000000000 3c 00000000000000000000000000000000 00 00000000000000000000000000000000 00000400 00000001 00000000 00200200       lo\n" +
			"20010db8000034000000000000000000 38 00000000000000000000000000000000 00 00000000000000000000000000000000 00000400 00000001 00000000 00200200       lo\n")
	}
	for lan, want := range map[string]string{"2001:db8:0:1200::1/64": "2001:db8:0:120f::1/64", "2001:db8:0:120f::1/64": "2001:db8:0:120e::1/64", "2001:db8:0:3400::1/64": "2001:db8:0:34ff::1/64", "2001:db8:0:5600::1/64": "", "fd00::1/64": ""} {
		res := func(string) []netip.Prefix { return []netip.Prefix{netip.MustParsePrefix(lan)} }
		if got := WithNet6(c, res).VPN.Address6; got != want {
			t.Errorf("%s: %q, want %q", lan, got, want)
		}
	}
	if d := VPN(c, nil); d == nil || d.Address6.IsValid() {
		t.Fatalf("%+v", d)
	}
	for _, bad := range []string{"10.0.0.1/24", "fe80::1/64", "fd10:77::/64", "fd10:77::1/120"} {
		c.VPN.Address6 = bad
		if c.Validate() == nil {
			t.Errorf("%s accepted", bad)
		}
	}
}
