package web

import (
	"fmt"
	"net/netip"

	"aisense/internal/config"
	"aisense/internal/sysinfo"
)

// The classic fault of a new firewall: the provider's modem hands WAN an
// address from the very network LAN uses. Nothing gets out, and nothing says
// why.
func clashes(c *config.Config, st sysinfo.Status) (out []string) {
	for _, w := range st.Interfaces {
		if i := c.Iface(w.ID); i == nil || i.Type != "wan" || i.Disabled {
			continue
		}
		for _, l := range c.Interfaces {
			lan, err := netip.ParsePrefix(l.Address)
			if l.ID == w.ID || l.Disabled || l.Type != "lan" || l.Mode != "static" || err != nil {
				continue
			}
			for _, a := range w.Addresses {
				if p, err := netip.ParsePrefix(a); err == nil && p.Addr().Is4() && p.Overlaps(lan) {
					out = append(out, fmt.Sprintf("%s and %s use the same network (%s). Nothing may get out: give %s another one, for example 192.168.10.1/24.", w.Name, l.Name, lan.Masked(), l.Name))
					break
				}
			}
		}
	}
	return out
}
