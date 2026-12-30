package engine

import (
	"os/exec"
	"strings"
	"testing"
)

// What reaches the disk: blocked names and everything that is no question,
// also from askers on a link-local address.
func TestQuietDNSFilter(t *testing.T) {
	_, p, _ := strings.Cut(onlyBlocked, "LogFilterPatterns=~")
	p = strings.TrimSpace(p)
	for line, dropped := range map[string]bool{
		"12 192.168.1.5/5353 reply example.com is 1.2.3.4":              true,
		"12 2001:db8::5/5353 query[A] example.com from 2001:db8::5":     true,
		"12 fe80::e69:7f7f:3f6b:eb4b%lan0/48654 reply a.com is 1.2.3.4": true,
		"12 fe80::1%enp5s0f0.10/1 config ads.com is NXDOMAIN":           false,
		"12 192.168.1.5/5353 config ads.com is NXDOMAIN":                false,
		// A name without a dot is no blocked name, only one that does not exist.
		"12 192.168.1.5/5353 config unifi is NXDOMAIN": true,
		"DHCPACK(lan0) 192.168.1.9":                    false,
	} {
		c := exec.Command("grep", "-qP", p)
		c.Stdin = strings.NewReader(line + "\n")
		if got := c.Run() == nil; got != dropped {
			t.Errorf("%q dropped=%v", line, got)
		}
	}
}
