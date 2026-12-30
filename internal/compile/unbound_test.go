package compile

import (
	"strings"
	"testing"

	"aisense/internal/config"
)

func TestUnbound(t *testing.T) {
	c := &config.Config{DNS: config.DNS{Upstreams: []string{"9.9.9.9"}, DNSSEC: true}}
	if s := Dnsmasq(c); Unbound(c) != "" || !strings.Contains(s, "\ndnssec\n") || !strings.Contains(s, "server=9.9.9.9") {
		t.Error(s)
	}
	c.DNS.Recursive = true
	s, u := Dnsmasq(c), Unbound(c)
	if strings.Contains(s, "\ndnssec\n") || !strings.Contains(s, "proxy-dnssec") || strings.Contains(s, "9.9.9.9") || !strings.Contains(s, "server=127.0.0.1#5335") {
		t.Error(s)
	}
	if !strings.HasPrefix(u, "# Generated") || !strings.Contains(u, "\nserver:\n  interface: 127.0.0.1\n") || !strings.Contains(u, "validator iterator") {
		t.Error(u)
	}
}
