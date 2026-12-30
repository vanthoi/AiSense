package config

import (
	"fmt"
	"net/netip"
)

// PickNetworks gives every VPN whose network was left empty one that nothing
// else here uses, so that nobody has to look for it. It comes before the VPNs
// hand out addresses. A network that was typed in is kept and checked by
// Validate; only that of a VPN which is off with nobody in it is dropped when
// something else took it since.
func (c *Config) PickNetworks() {
	used := c.usedNetworks()
	taken := func(p netip.Prefix) bool {
		for _, u := range used {
			if u.Overlaps(p) {
				return true
			}
		}
		return false
	}
	pick := func(value *string, preferred string, inUse bool) {
		p, err := netip.ParsePrefix(*value)
		if *value != "" && !inUse && err == nil && taken(p) {
			*value = ""
		}
		if *value == "" && inUse {
			*value = freeNetwork(netip.MustParsePrefix(preferred), taken)
			p, err = netip.ParsePrefix(*value)
		}
		if err == nil && *value != "" {
			used = append(used, p.Masked())
		}
	}
	pick(&c.VPN.Address, vpnAddress, c.VPN.Enabled || len(c.VPN.Peers)+len(c.VPN.Sites) > 0)
	pick(&c.OpenVPN.Address, openvpnAddress, c.OpenVPN.Enabled || len(c.OpenVPN.Users) > 0)
	pick(&c.IPsec.Mobile.Network, ipsecNetwork, c.IPsec.Mobile.Enabled)
}

// usedNetworks are the IPv4 networks of everything but the three VPNs above.
func (c *Config) usedNetworks() (out []netip.Prefix) {
	add := func(values ...string) {
		for _, v := range values {
			p, err := netip.ParsePrefix(v)
			if a, e := netip.ParseAddr(v); e == nil {
				p, err = netip.PrefixFrom(a, a.BitLen()), nil
			}
			// A default route, or half of everything, is not a network in use.
			if err == nil && p.Addr().Is4() && p.Bits() >= 8 {
				out = append(out, p.Masked())
			}
		}
	}
	for _, i := range c.Interfaces {
		add(i.Address)
	}
	for _, v := range c.VirtualIPs {
		add(v.Address)
	}
	for _, r := range c.Routing.Static {
		add(r.Network)
	}
	for _, s := range c.VPN.Sites {
		add(s.Networks...)
	}
	for _, t := range c.IPsec.Tunnels {
		add(t.Remote...)
		add(t.Local...)
	}
	add(c.PPPoEServer.Address)
	return out
}

// freeNetwork is preferred, or the next network like it that is not taken. The
// address of this machine keeps its place in it.
func freeNetwork(preferred netip.Prefix, taken func(netip.Prefix) bool) string {
	b := preferred.Addr().As4()
	try := func(x, y, z byte) string {
		p := netip.PrefixFrom(netip.AddrFrom4([4]byte{x, y, z, b[3]}), preferred.Bits())
		if taken(p.Masked()) {
			return ""
		}
		return p.String()
	}
	for n := int(b[1]); n < 250; n++ {
		if s := try(10, byte(n), b[2]); s != "" {
			return s
		}
	}
	for n := 16; n < 32; n++ {
		if s := try(172, byte(n), 77); s != "" {
			return s
		}
	}
	for n := 200; n < 255; n++ {
		if s := try(192, 168, byte(n)); s != "" {
			return s
		}
	}
	return fmt.Sprint(preferred) // Validate says what is wrong with it
}
