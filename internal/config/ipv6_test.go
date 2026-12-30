package config

import "testing"

func TestIPv6(t *testing.T) {
	for _, x := range []struct {
		name     string
		wan, lan IPv6
		ok       bool
	}{
		{"off", IPv6{}, IPv6{}, true},
		{"track", IPv6{Mode: "dhcp"}, IPv6{Mode: "track", Subnet: "ff", RA: RA{Mode: "stateless"}}, true},
		{"subnet beyond the prefix", IPv6{Mode: "dhcp", PrefixSize: 60}, IPv6{Mode: "track", Subnet: "10"}, false},
		{"one network only", IPv6{Mode: "dhcp", PrefixSize: 64}, IPv6{Mode: "track", Subnet: "0"}, true},
		{"track without a prefix", IPv6{Mode: "slaac"}, IPv6{Mode: "track"}, false},
		{"LAN from RA", IPv6{}, IPv6{Mode: "slaac"}, false},
		{"range", IPv6{}, IPv6{Mode: "static", Address: "fd00:1::1/64", Server: true, RA: RA{Mode: "assisted"}, Start: "::1000", End: "::1fff"}, true},
		{"range reversed", IPv6{}, IPv6{Mode: "static", Address: "fd00:1::1/64", Server: true, RA: RA{Mode: "assisted"}, Start: "::2", End: "::1"}, false},
		{"server nobody asks", IPv6{}, IPv6{Mode: "static", Address: "fd00:1::1/64", Server: true, Start: "::1", End: "::2", RA: RA{Mode: "unmanaged"}}, false},
		{"managed without a server", IPv6{}, IPv6{Mode: "static", Address: "fd00:1::1/64", RA: RA{Mode: "managed"}}, false},
		{"lifetime below the interval", IPv6{}, IPv6{Mode: "static", Address: "fd00:1::1/64", RA: RA{Mode: "router", Lifetime: 60}}, false},
		{"DNS text", IPv6{}, IPv6{Mode: "static", Address: "fd00:1::1/64", RA: RA{Mode: "router", DNS: []string{"fd00::1]\n"}}}, false},
		{"not a /64", IPv6{}, IPv6{Mode: "static", Address: "fd00:1::1/80", RA: RA{Mode: "stateless"}}, false},
		{"link-local", IPv6{}, IPv6{Mode: "static", Address: "fe80::1/64"}, false},
		{"gateway", IPv6{Mode: "static", Address: "2001:db8::2/64", Gateway: "fe80::1"}, IPv6{}, true},
		{"gateway with a zone", IPv6{Mode: "static", Address: "2001:db8::2/64", Gateway: "fe80::1%wan0"}, IPv6{}, false},
		{"served on WAN", IPv6{Mode: "static", Address: "2001:db8::2/64", RA: RA{Mode: "stateless"}}, IPv6{}, false},
	} {
		c := vpnConfig(0)
		c.VPN = VPN{}
		w := c.Iface("wan")
		w.Mode, w.IPv6, c.Iface("lan").IPv6 = "dhcp", x.wan, x.lan
		if err := c.Validate(); (err == nil) != x.ok {
			t.Errorf("%s: %v", x.name, err)
		}
		if w.Mode = "pppoe"; x.ok && c.Validate() != nil {
			t.Errorf("%s: refused over PPPoE: %v", x.name, c.Validate())
		}
	}
}

func TestConvertGive(t *testing.T) {
	for give, want := range map[string]string{"slaac": "stateless", "both": "assisted", "dhcp": "managed"} {
		c := vpnConfig(0)
		c.VPN = VPN{}
		c.Iface("lan").IPv6 = IPv6{Mode: "static", Address: "fd00:1::1/64", Give: give, Start: "::1000", End: "::1fff"}
		c.Normalize()
		if v := c.Iface("lan").IPv6; v.RA.Mode != want || v.Server != (give != "slaac") || v.Give != "" || c.Validate() != nil {
			t.Errorf("%s: %+v %v", give, v, c.Validate())
		}
	}
}
