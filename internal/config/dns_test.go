package config

import (
	"strings"
	"testing"
)

func TestDNSServers(t *testing.T) {
	d := DNS{Upstreams: []string{"9.9.9.9", "192.0.2.1#dns.example.com", "192.0.2.2"}}
	s := d.Servers()
	if s[0] != (DNSServer{"9.9.9.9", "dns.quad9.net"}) || s[1] != (DNSServer{"192.0.2.1", "dns.example.com"}) || s[2].Name != "" {
		t.Errorf("%v", s)
	}
	if err := d.validate(); err != nil {
		t.Error("a name is only needed for encryption:", err)
	}
	for _, bad := range []DNS{{Upstreams: d.Upstreams, Encrypt: true}, {Encrypt: true}, {Upstreams: []string{"dns.google"}},
		{Upstreams: []string{"1.1.1.1#a b"}, Encrypt: true}, {Upstreams: []string{"1.1.1.1#x.com\nDNSOverTLS=no"}, Encrypt: true},
		{Domain: "a b"}, {Hosts: []HostName{{Name: "x\ny", IP: "192.168.1.2"}}}, {Hosts: []HostName{{Name: "nas", IP: "no"}}},
		{Domains: []Forward{{Domain: "corp/x", IP: "10.0.0.1"}}}, {Upstreams: []string{"1.1.1.1"}, Encrypt: true, FromProvider: true}} {
		if bad.validate() == nil {
			t.Errorf("accepted %q", strings.Join(bad.Upstreams, " "))
		}
	}
}
