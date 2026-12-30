package compile

import (
	"fmt"
	"strings"
)

// served opens what this machine told the networks to ask it for: names where
// DHCP names it as DNS server, and the time when it is served. It comes after
// the rules of the interfaces, so one who blocks either still does.
func (g *gen) served() {
	var names, clock []string
	for _, i := range g.c.Interfaces {
		if i.Disabled || i.Type != "lan" {
			continue
		}
		if i.DHCP.Enabled && len(i.DHCP.DNS) == 0 {
			names = append(names, fmt.Sprintf("%q", i.L3()))
		}
		if g.c.Time.Serve {
			clock = append(clock, fmt.Sprintf("%q", i.L3()))
		}
	}
	if len(names) > 0 {
		g.p("\t\tiifname { %s } meta nfproto ipv4 meta l4proto { tcp, udp } th dport 53 counter accept comment \"dns of dhcp\"", strings.Join(names, ", "))
	}
	if len(clock) > 0 {
		g.p("\t\tiifname { %s } udp dport 123 counter accept comment \"time server\"", strings.Join(clock, ", "))
	}
}
