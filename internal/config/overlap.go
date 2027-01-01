package config

import (
	"fmt"
	"net/netip"
	"strings"
)

// use is one network or address and what holds it. Every feature that takes
// addresses belongs here, so that a clash is always told with the name of the
// one that has them: an address nobody can trace looks like an intruder's.
type use struct {
	p     netip.Prefix
	who   string
	iface string // the id, for a network of an interface
	far   bool   // behind a tunnel: two of these may name the same network
	vip   bool   // lives inside the network of its interface
}

func (c *Config) uses() (out []use) {
	add := func(who, a string, far bool) {
		if p, err := netip.ParsePrefix(a); err == nil && p.Bits() > 0 {
			out = append(out, use{p: p, who: who, far: far})
		}
	}
	for _, i := range c.Interfaces {
		if i.Disabled {
			continue
		}
		name := i.Name
		if name == "" {
			name = i.ID
		}
		if p, err := netip.ParsePrefix(i.Address); err == nil && i.Mode == "static" {
			out = append(out, use{p: p, who: name, iface: i.ID})
		}
		if p, err := netip.ParsePrefix(i.IPv6.Address); err == nil && i.IPv6.Mode == "static" {
			out = append(out, use{p: p, who: name, iface: i.ID})
		}
	}
	if c.VPN.Enabled {
		add("WireGuard", c.VPN.Address, false)
		add("WireGuard", c.VPN.Address6, false)
		for _, s := range c.VPN.Sites {
			for _, n := range s.Networks {
				if !s.Disabled {
					add("site "+s.Name+" (WireGuard)", n, true)
				}
			}
		}
	}
	if c.OpenVPN.Enabled {
		add("OpenVPN", c.OpenVPN.Address, false)
		add("OpenVPN", c.OpenVPN.Address6, false)
	}
	if c.IPsec.Mobile.Enabled {
		add("IPsec clients", c.IPsec.Mobile.Network, false)
		add("IPsec clients", c.IPsec.Mobile.Network6, false)
	}
	for _, t := range c.IPsec.Tunnels {
		for _, n := range t.Remote {
			if !t.Disabled {
				add("IPsec "+t.Name, n, true)
			}
		}
	}
	if c.PPPoEServer.Enabled {
		add("PPPoE server", c.PPPoEServer.Address, false)
	}
	for _, v := range c.VirtualIPs {
		if p, err := netip.ParsePrefix(v.Address); err == nil {
			out = append(out, use{p: netip.PrefixFrom(p.Addr(), p.Addr().BitLen()), who: "virtual IP " + p.Addr().String(), iface: v.Interface, vip: true})
		}
	}
	return out
}

type clash struct{ a, b use }

// NewOverlap refuses two features on the same addresses: the machine could not
// tell which of them leads there. An overlap that was already there (in what
// runs, in the draft, in the backup being loaded) is let through: a machine and
// an older backup stay usable, whatever a newer version has come to refuse.
func NewOverlap(now *Config, was ...*Config) error {
	key := func(x clash) string {
		return strings.Join([]string{x.a.who, x.a.p.Masked().String(), x.b.who, x.b.p.Masked().String()}, "|")
	}
	had := map[string]bool{}
	for _, c := range was {
		for _, x := range c.overlaps() {
			had[key(x)] = true
		}
	}
	for _, x := range now.overlaps() {
		if had[key(x)] {
			continue
		}
		if x.a.iface != "" && x.b.iface != "" && !x.a.vip && !x.b.vip {
			return fmt.Errorf("interface %s: its network overlaps that of interface %s", x.b.iface, x.a.iface)
		}
		return fmt.Errorf("the address %s of %s clashes with %s, which %s already uses", x.b.p, x.b.who, x.a.p, x.a.who)
	}
	return nil
}

func (c *Config) overlaps() (out []clash) {
	all := c.uses()
	for n, b := range all {
		for _, a := range all[:n] {
			switch {
			case a.far && b.far, a.who == b.who && a.iface == b.iface:
			case a.vip && b.iface != "" && !b.vip && a.p.Addr() != b.p.Addr():
			case b.vip && a.iface != "" && !a.vip && b.p.Addr() != a.p.Addr():
			case a.p.Overlaps(b.p):
				out = append(out, clash{a, b})
			}
		}
	}
	return out
}
