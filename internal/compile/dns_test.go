package compile

import (
	"strings"
	"testing"

	"aisense/internal/config"
)

func TestEncryptedDNS(t *testing.T) {
	c := config.Default([]config.Interface{{ID: "wan", Device: "wan0", Type: "wan", Mode: "dhcp"}})
	c.DNS.Upstreams = []string{"1.1.1.1", "192.0.2.1#dns.example.com"}
	if Resolved(c) != "" || !strings.Contains(Dnsmasq(c), "\nserver=192.0.2.1\n") {
		t.Error("off: plain addresses only, a # would mean a port to dnsmasq")
	}
	c.DNS.Encrypt = true
	r, d := Resolved(c), Dnsmasq(c)
	for _, want := range []string{"\nDNS=1.1.1.1#cloudflare-dns.com 192.0.2.1#dns.example.com\n", "\nDNSOverTLS=yes\n", "\nDomains=~.\n"} {
		if !strings.Contains(r, want) {
			t.Errorf("missing %q in\n%s", want, r)
		}
	}
	if strings.Count(d, "server=") != 1 || !strings.Contains(d, "\nserver=127.0.0.54\n") {
		t.Errorf("dnsmasq must not ask anyone else:\n%s", d)
	}
}

func TestDNSOptions(t *testing.T) {
	c := config.Default(nil)
	c.DNS = config.DNS{Upstreams: []string{"1.1.1.1"}, Domain: "home.arpa", RebindProtect: true, FromProvider: true,
		Hosts: []config.HostName{{Name: "nas", IP: "192.168.1.5"}}, Domains: []config.Forward{{Domain: "corp.example", IP: "10.1.1.1"}}}
	got := Dnsmasq(c)
	for _, w := range []string{"resolv-file=", "domain=home.arpa\n", "local=/home.arpa/", "host-record=nas,nas.home.arpa,192.168.1.5", "server=/corp.example/10.1.1.1", "rebind-domain-ok=/corp.example/", "stop-dns-rebind", "server=1.1.1.1"} {
		if !strings.Contains(got, w) {
			t.Error("missing", w, "in", got)
		}
	}
	if strings.Contains(got, "no-resolv") {
		t.Error("the provider's servers are not asked")
	}
	c.DNS = config.DNS{}
	if !strings.Contains(Dnsmasq(c), "no-resolv") {
		t.Error("no-resolv is gone")
	}
}

func TestTimeRedirect(t *testing.T) {
	c := config.Default([]config.Interface{{ID: "wan", Name: "WAN", Device: "wan0", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Name: "LAN", Device: "lan0", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}})
	c.Time = config.Time{Serve: true, Redirect: true}
	rs, err := Nftables(c, nil)
	if err != nil || !strings.Contains(rs, `iifname { "lan0" } udp dport 123 redirect`) || !strings.Contains(rs, "ct status dnat udp dport 123 accept") {
		t.Error(err, rs)
	}
}

func TestVirtualIP(t *testing.T) {
	c := config.Default([]config.Interface{{ID: "wan", Name: "WAN", Device: "wan0", MAC: "02:00:00:00:00:01", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Name: "LAN", Device: "lan0", MAC: "02:00:00:00:00:02", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}})
	c.VirtualIPs = []config.VirtualIP{{Interface: "wan", Address: "203.0.113.10/32"}}
	c.PortForwards = []config.PortForward{{ID: "p", Enabled: true, Interface: "wan", Proto: "tcp", Src: "any", Port: "80", Target: "192.168.1.5", To: "203.0.113.10"}}
	rs, err := Nftables(c, nil)
	if err != nil || !strings.Contains(rs, `iifname "wan0" ip daddr 203.0.113.10 meta nfproto ipv4 tcp dport 80`) {
		t.Fatal(err, rs)
	}
	if n := Netplan(c); !strings.Contains(n, "203.0.113.10/32") {
		t.Error(n)
	}
	c.PortForwards[0].To = "203.0.113.11"
	if c.Validate() == nil {
		t.Error("an address that is not there")
	}
}
