package compile

import (
	"net/netip"
	"strings"
	"testing"

	"aisense/internal/config"
)

func cfg() *config.Config {
	c := config.Default([]config.Interface{
		{ID: "wan", Name: "WAN", Device: "wan0", MAC: "02:00:00:00:00:01", Type: "wan", Mode: "dhcp", BlockPrivate: true},
		{ID: "lan", Name: "LAN", Device: "lan0", MAC: "02:00:00:00:00:02", Type: "lan", Mode: "static", Address: "192.168.1.1/24"},
	})
	c.Rules[0].ID = "r0"
	return c
}

func ruleset(t *testing.T, c *config.Config, r Resolver) string {
	t.Helper()
	s, err := Nftables(c, r)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestRules(t *testing.T) {
	c := cfg()
	c.Aliases = []config.Alias{{Name: "mix", Type: "address", Values: []string{"10.0.0.0/8", "2001:db8::/32"}}}
	c.Rules = append(c.Rules,
		config.Rule{ID: "r1", Enabled: true, Interface: "wan", Action: "block", Proto: "tcp", Src: "@mix", Dst: "self", DstPort: "80,443", Log: true},
		config.Rule{ID: "r2", Enabled: false, Interface: "wan", Action: "pass", Proto: "any", Src: "any", Dst: "any"},
		// wan has no known address here: the rule must vanish, not widen to any.
		config.Rule{ID: "r3", Enabled: true, Interface: "lan", Action: "pass", Proto: "any", Src: "any", Dst: "wan:addr"})
	s := ruleset(t, c, nil)
	for _, want := range []string{
		`ip saddr { 192.168.1.0/24 } counter accept comment "r:r0"`,
		`meta nfproto ipv4 ip saddr @a4_mix fib daddr type local meta l4proto tcp th dport { 80, 443 } counter drop comment "r:r1"`,
		`meta nfproto ipv6 ip6 saddr @a6_mix`,
		`log prefix "aisense:block:r1:"`,
		`iifname "lan0" tcp dport { 22, 8443 } counter accept comment "anti-lockout"`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q", want)
		}
	}
	for _, bad := range []string{"r:r2", "r:r3", `iifname "wan0" tcp dport { 22`} {
		if strings.Contains(s, bad) {
			t.Errorf("unexpected %q", bad)
		}
	}
	live := func(d string) []netip.Prefix {
		if d == "wan0" {
			return []netip.Prefix{netip.MustParsePrefix("203.0.113.2/24")}
		}
		return nil
	}
	if s := ruleset(t, c, live); !strings.Contains(s, `ip daddr { 203.0.113.2 } counter accept comment "r:r3"`) {
		t.Error("wan:addr not resolved from the live address")
	}
}

func TestFiles(t *testing.T) {
	c := cfg()
	c.Interfaces[1].DHCP = config.DHCP{Enabled: true, Start: "192.168.1.100", End: "192.168.1.200", Lease: "12h",
		Static: []config.StaticLease{{MAC: "AA:BB:CC:00:11:22", IP: "192.168.1.5", Name: "nas"}}}
	d := Dnsmasq(c)
	for _, want := range []string{"interface=lan0\n", "set:lan,192.168.1.100,192.168.1.200,255.255.255.0,12h", "dhcp-host=aa:bb:cc:00:11:22,192.168.1.5,nas"} {
		if !strings.Contains(d, want) {
			t.Errorf("dnsmasq missing %q", want)
		}
	}
	name, link := LinkFile(c.Interfaces[0].MAC, c.Interfaces[0].Device)
	if name != "10-aisense-wan0.link" || !strings.Contains(link, "MACAddress=02:00:00:00:00:01\n") || !strings.Contains(link, "Name=wan0\n") {
		t.Errorf("%s:\n%s", name, link)
	}
	c.Interfaces[0].Mode, c.Interfaces[1].Mode = "external", "external"
	c.Interfaces[1].DHCP.Enabled = false
	if Netplan(c) != "" || !strings.Contains(Dnsmasq(c), "interface=aisense-none") {
		t.Error("external interfaces must stay untouched")
	}
}

func TestInterfaceOptions(t *testing.T) {
	base := func() *config.Config {
		return &config.Config{Hostname: "fw", Admin: config.Admin{User: "admin", PasswordHash: "x"}, Web: config.Web{Port: 8443}, DNS: config.DNS{Upstreams: []string{"1.1.1.1"}}, Interfaces: []config.Interface{
			{ID: "wan", Name: "WAN", Device: "wan0", MAC: "02:00:00:00:00:01", Type: "wan", Mode: "pppoe", BlockBogons: true, PPPoE: config.PPPoE{User: "u", Password: "p"}},
			{ID: "lan", Name: "LAN", Device: "lan0", MAC: "02:00:00:00:00:02", Type: "lan", Mode: "static", Address: "192.168.1.1/24", MTU: 9000,
				DHCP: config.DHCP{Enabled: true, Start: "192.168.1.100", End: "192.168.1.200", Lease: "12h"}},
			{ID: "mgmt", Name: "M", Device: "mgmt0", MAC: "02:00:00:00:00:03", Type: "mgmt", Mode: "dhcp"}}}
	}
	c := base()
	if n := Netplan(c); strings.Count(n, "dhcp-identifier: mac") != 1 {
		t.Errorf("the DHCP identity must follow the MAC:\n%s", n)
	}
	if n := Netplan(c); strings.Count(n, "mtu:") != 1 || !strings.Contains(n, "mtu: 9000") {
		t.Errorf("only the LAN has an MTU of its own:\n%s", n)
	}
	if p := PPPoE(c); !strings.Contains(p, `"mtu": 1492`) {
		t.Errorf("PPPoE must default to 1492: %s", p)
	}
	c.Interfaces[0].PPPoE.MTU = 1500
	if n := Netplan(c); !strings.Contains(n, "mtu: 1508") {
		t.Errorf("1500 through PPPoE needs a 1508-byte card MTU:\n%s", n)
	}
	if r, err := Nftables(c, nil); err != nil || !strings.Contains(r, `drop comment "bogon"`) || strings.Contains(r, `comment "off"`) {
		t.Errorf("bogon rule missing: %v", err)
	}
	c.Interfaces[0].Disabled, c.Interfaces[1].Disabled = true, true
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	r, _ := Nftables(c, nil)
	if strings.Count(r, `comment "off"`) != 8 { // in, forward in and out, out; two interfaces
		t.Errorf("a disabled interface must pass nothing:\n%s", r)
	}
	if PPPoE(c) != "" || strings.Contains(Netplan(c), "192.168.1.1") || strings.Contains(Dnsmasq(c), "interface=lan0") {
		t.Error("a disabled interface must have no address and no services")
	}
	c.Interfaces[2].Disabled = true
	if c.Validate() == nil {
		t.Error("turning off every way in must be refused")
	}
}

func TestStripDynamic(t *testing.T) {
	const empty = "table inet x {\n\tset g_ban_scan {\n\t\ttype ipv4_addr\n\t\tsize 65535\n\t\ttimeout 1h\n\t}\n\n\tset a4_x {\n\t\telements = { 1.1.1.1 }\n\t}\n}"
	full := strings.Replace(empty, "size 65535", "size 65535\t# count 3", 1)
	full = strings.Replace(full, "timeout 1h\n", "timeout 1h\n\t\telements = { 1.2.3.4 expires 59m,\n\t\t\t     5.6.7.8 timeout 5m }\n", 1)
	if full == empty || StripDynamic(full) != empty || StripDynamic(empty) != empty {
		t.Errorf("%s", StripDynamic(full))
	}
}

func TestPacketWorkIsSpreadOverAllCores(t *testing.T) {
	name, s := LinkFile("00:0C:29:E9:DC:26", "wan0")
	if name != "10-aisense-wan0.link" || !strings.Contains(s, "\nName=wan0\n") || !strings.Contains(s, "\nReceivePacketSteeringCPUMask=all\n") {
		t.Errorf("%s:\n%s", name, s)
	}
}
