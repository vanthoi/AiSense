package compile

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"strconv"
	"strings"

	"aisense/internal/config"
	"aisense/internal/wg"
)

// VPN describes the WireGuard device, or nil when it is off or its keys
// cannot be read on this machine.
func VPN(c *config.Config, res Resolver) *wg.Device {
	c = WithNet6(acting(c), res)
	v := c.VPN
	if !v.Enabled || v.Locked() {
		return nil
	}
	a, err := netip.ParsePrefix(v.Address)
	if err != nil {
		return nil
	}
	d := &wg.Device{Name: config.VPNDevice, PrivateKey: v.PrivateKey, Port: v.EffectivePort(), Address: a, MTU: c.VPNMTU()}
	d.Address6, _ = v.Net6()
	for _, p := range v.Peers {
		pub, e1 := p.Public()
		ip, e2 := netip.ParseAddr(p.IP)
		if !p.Disabled && e1 == nil && e2 == nil {
			var nets []netip.Prefix
			if !p.Only6() {
				nets = append(nets, netip.PrefixFrom(ip, ip.BitLen()))
			}
			if a, ok := v.PeerIP6(p); ok {
				nets = append(nets, netip.PrefixFrom(a, a.BitLen()))
			}
			d.Peers = append(d.Peers, wg.Peer{PublicKey: pub, SharedKey: p.SharedKey, Nets: nets})
		}
	}
	addSites(c, d)
	return d
}

// VPNClient renders the settings one device needs, in WireGuard's own format.
// host is the address it connects to.
func VPNClient(c *config.Config, p config.Peer, host string, res Resolver) (string, error) {
	if p.PublicKey != "" {
		return "", errors.New("this device made its own key, so its settings are on the device and cannot be shown here")
	}
	pub, err := wg.PublicKey(c.VPN.PrivateKey)
	if err != nil {
		return "", err
	}
	server, err := netip.ParsePrefix(c.VPN.Address)
	if err != nil {
		return "", err
	}
	c = WithNet6(c, res)
	if _, ok := c.VPN.PeerIP6(p); p.Only6() && !ok {
		return "", errors.New("this device uses IPv6 only, and the VPN has no IPv6 network at this moment")
	}
	if p.Via == "ipv6" {
		host = c.VPN.Host6
	}
	if host == "" {
		return "", errors.New("WAN has no IP address, so there is nothing to connect to. Enter the address people connect to")
	}
	routes, dns := []string{"0.0.0.0/0", "::/0"}, "DNS = "+server.Addr().String()+"\n"
	own := []string{p.IP + "/32"}
	// The families this device sends through the VPN.
	six, has6 := c.VPN.Net6()
	if a, ok := c.VPN.PeerIP6(p); ok {
		own = append(own, a.String()+"/128")
	} else {
		has6 = false
	}
	only6 := has6 && p.Only6()
	if only6 {
		// All of IPv6 in two halves: the app on a phone takes "::/0" to mean that
		// nothing may pass outside, and would cut off IPv4 altogether.
		own, routes, dns = own[1:], []string{"::/1", "8000::/1"}, "DNS = "+six.Addr().String()+"\n"
	}
	// "::/0" alone makes the app on a phone let nothing pass outside the
	// tunnel, so IPv4 is cut off on the phone itself, at once. WireGuard on a
	// computer does not do that.
	if only6 && p.Family == "ipv6only" {
		routes = []string{"::/0"}
	}
	if p.Access == "home" {
		// No DNS: names, web and games of the device stay on its own connection.
		routes, dns = nil, ""
		if !only6 {
			routes = append(routes, server.Addr().String()+"/32")
		}
		if has6 {
			routes = append(routes, six.Addr().String()+"/128")
		}
		if res == nil {
			res = func(string) []netip.Prefix { return nil }
		}
		g := &gen{c: c, res: res}
		for _, i := range c.Interfaces {
			if i.Type == "lan" && !i.Disabled {
				for _, n := range g.ifacePrefixes(i) {
					four := n.Addr().Is4()
					if r := n.Masked().String(); (four && !only6 || !four && has6) && !slices.Contains(routes, r) {
						routes = append(routes, r)
					}
				}
			}
		}
	}
	// No keepalive: it would only drain the battery of a phone.
	return fmt.Sprintf("[Interface]\nPrivateKey = %s\nAddress = %s\n%sMTU = %d\n\n[Peer]\nPublicKey = %s\nPresharedKey = %s\nAllowedIPs = %s\nEndpoint = %s\n",
		p.PrivateKey, strings.Join(own, ", "), dns, c.VPNMTU(), pub, p.SharedKey, strings.Join(routes, ", "), net.JoinHostPort(host, strconv.Itoa(c.VPN.EffectivePort()))), nil
}

// vpnInput lets devices connect, and reach the DNS server and the admin page
// if they may. WireGuard itself answers nobody without a known key.
func (g *gen) vpnInput() {
	if !g.c.VPN.Enabled {
		return
	}
	if w := g.wans(); w != "" {
		g.p("\t\tiifname { %s } udp dport %d counter accept comment \"vpn\"", w, g.c.VPN.EffectivePort())
	}
	g.p("\t\tiifname %q icmp type echo-request accept", config.VPNDevice)
	_, has6 := g.c.VPN.Net6()
	if has6 {
		g.p("\t\tiifname %q icmpv6 type echo-request accept", config.VPNDevice)
	}
	g.p("\t\tiifname %q meta l4proto { tcp, udp } th dport 53 accept", config.VPNDevice)
	if l := g.vpnIPs(func(p config.Peer) bool { return p.Admin }); l != "" {
		g.p("\t\tiifname %q ip saddr { %s } tcp dport %s counter accept", config.VPNDevice, l, adminPorts(g.c))
	}
	if l := g.vpnIP6s(func(p config.Peer) bool { return p.Admin }); l != "" {
		g.p("\t\tiifname %q ip6 saddr { %s } tcp dport %s counter accept", config.VPNDevice, l, adminPorts(g.c))
	}
	g.siteInput()
}

func (g *gen) vpnIPs(want func(config.Peer) bool) string {
	var l []string
	for _, p := range g.c.VPN.Peers {
		if !p.Disabled && want(p) {
			l = append(l, p.IP)
		}
	}
	return strings.Join(l, ", ")
}

func (g *gen) vpnIP6s(want func(config.Peer) bool) string {
	var l []string
	for _, p := range g.c.VPN.Peers {
		if a, ok := g.c.VPN.PeerIP6(p); ok && !p.Disabled && want(p) {
			l = append(l, a.String())
		}
	}
	return strings.Join(l, ", ")
}

// vpnForward says where devices may go. What a device was told to send through
// the VPN is no protection: it could simply send more.
func (g *gen) vpnForward() {
	if !g.c.VPN.Enabled {
		return
	}
	g.siteForward()
	var lans []string
	for _, i := range g.c.Interfaces {
		if i.Type == "lan" && !i.Disabled {
			lans = append(lans, fmt.Sprintf("%q", i.L3()))
		}
	}
	to := strings.Join(lans, ", ")
	for _, a := range []string{"home", "all"} {
		if a == "all" {
			if w := g.wans(); w != "" && to != "" {
				to += ", " + w
			} else {
				to += w
			}
		}
		if l := g.vpnIPs(func(p config.Peer) bool { return p.Access == a }); l != "" && to != "" {
			g.p("\t\tiifname %q ip saddr { %s } oifname { %s } counter accept comment \"vpn %s\"", config.VPNDevice, l, to, a)
		}
		if l := g.vpnIP6s(func(p config.Peer) bool { return p.Access == a }); l != "" && to != "" {
			g.p("\t\tiifname %q ip6 saddr { %s } oifname { %s } counter accept comment \"vpn %s\"", config.VPNDevice, l, to, a)
		}
	}
}
