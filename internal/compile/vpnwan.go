package compile

import (
	"encoding/binary"
	"net/netip"
	"slices"

	"aisense/internal/config"
)

// WithNet6 returns c with every VPN that takes its IPv6 network from WAN given
// the one it has at this moment, or none while the provider has given none. Any
// other c is returned as it is.
func WithNet6(c *config.Config, res Resolver) *config.Config {
	wg, ovpn := c.VPN.Address6 == config.VPNFromWAN, c.OpenVPN.Address6 == config.VPNFromWAN
	ipsec := c.IPsec.Mobile.Network6 == config.VPNFromWAN
	if !wg && !ovpn && !ipsec {
		return c
	}
	n := *c
	if wg {
		n.VPN.Address6 = wanNet6(c, res, 0)
		n.VPN.Peers = slices.Clone(c.VPN.Peers)
		for i := range n.VPN.Peers {
			n.VPN.Peers[i].IP6 = "" // of another network
		}
	}
	if ovpn {
		// Not the one WireGuard would take, on or off: it does not move when
		// that one is switched.
		n.OpenVPN.Address6 = wanNet6(c, res, 1)
	}
	if ipsec {
		n.IPsec.Mobile.Network6 = wanNet6(c, res, 2)
	}
	return &n
}

// wanNet6 takes a /64 of the prefix WAN was given, seen from a LAN that has a
// part of it: counted from the last one, leaving out the one of that LAN. nth 0
// is the first such.
func wanNet6(c *config.Config, res Resolver, nth int) string {
	if res == nil {
		return ""
	}
	given := delegated()
	for _, i := range c.Interfaces {
		if i.Type != "lan" || i.Disabled || i.IPv6.Mode != "track" {
			continue
		}
		for _, p := range res(i.L3()) {
			a := p.Addr()
			k := slices.IndexFunc(given, func(d netip.Prefix) bool { return d.Contains(a) })
			if k < 0 {
				continue
			}
			whole := netip.PrefixFrom(a, 64).Masked().Addr().As16()
			lan := [8]byte(whole[:8])
			left := nth
			for back := uint64(0); back < 1<<min(64-given[k].Bits(), 16); back++ {
				b := a.As16()
				copy(b[:8], lan[:8])
				clear(b[8:])
				host := uint64(1)<<(64-given[k].Bits()) - 1
				high := binary.BigEndian.Uint64(b[:8])&^host | (host - back)
				binary.BigEndian.PutUint64(b[:8], high)
				if [8]byte(b[:8]) == lan {
					continue
				}
				if left == 0 {
					b[15] = 1
					return netip.PrefixFrom(netip.AddrFrom16(b), 64).String()
				}
				left--
			}
			return ""
		}
	}
	return ""
}
