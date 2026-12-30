package config

import (
	"fmt"
	"net/netip"
	"strings"
)

// VirtualIP is one more address on an interface.
type VirtualIP struct {
	Interface string `json:"interface"`
	Address   string `json:"address"` // with the size of its network, "203.0.113.10/32"
	Note      string `json:"note,omitempty"`
}

func (c *Config) validateVirtualIPs() error {
	seen := map[netip.Addr]bool{netip.MustParseAddr(BlockIP): true}
	for _, i := range c.Interfaces {
		for _, a := range []string{i.Address, i.IPv6.Address} {
			if p, err := netip.ParsePrefix(a); err == nil {
				seen[p.Addr()] = true
			}
		}
	}
	for _, v := range c.VirtualIPs {
		i := c.Iface(v.Interface)
		if i == nil || i.Mode != "static" && i.Mode != "dhcp" {
			return fmt.Errorf("virtual IP %s: choose an interface with a static address or DHCP", v.Address)
		}
		p, err := netip.ParsePrefix(v.Address)
		if err != nil || !p.Addr().IsGlobalUnicast() || p.Addr().Is4In6() {
			return fmt.Errorf("virtual IP: %q is not an address with its network size", v.Address)
		}
		if seen[p.Addr()] {
			return fmt.Errorf("virtual IP %s: this address is already in use here", v.Address)
		}
		seen[p.Addr()] = true
		if len(v.Note) > 200 || strings.ContainsAny(v.Note, "\r\n") {
			return fmt.Errorf("virtual IP %s: the note is too long", v.Address)
		}
	}
	for _, f := range c.PortForwards {
		if f.To == "" {
			continue
		}
		ok := false
		for _, v := range c.VirtualIPs {
			p, _ := netip.ParsePrefix(v.Address)
			ok = ok || v.Interface == f.Interface && p.Addr().Is4() && p.Addr().String() == f.To
		}
		if !ok {
			return fmt.Errorf("port NAT %s: %s is not a virtual IP of that interface", f.Port, f.To)
		}
	}
	return nil
}
