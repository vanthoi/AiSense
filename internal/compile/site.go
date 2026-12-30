package compile

import (
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"

	"aisense/internal/config"
	"aisense/internal/wg"
)

func sites(c *config.Config) (l []config.Site) {
	for _, s := range c.VPN.Sites {
		if c.VPN.Enabled && !s.Disabled {
			l = append(l, s)
		}
	}
	return l
}

// addSites joins the other networks to the device.
func addSites(c *config.Config, d *wg.Device) {
	for _, s := range sites(c) {
		p := wg.Peer{PublicKey: s.PublicKey, SharedKey: s.SharedKey, Host: s.Host, Port: s.EffectivePort()}
		for _, n := range s.Networks {
			if x, err := netip.ParsePrefix(n); err == nil {
				p.Nets = append(p.Nets, x)
			}
		}
		d.Peers = append(d.Peers, p)
		d.Routes = append(d.Routes, p.Nets...)
	}
	if len(d.Routes) == 0 {
		return
	}
	// What this machine sends there itself comes from its LAN address: the
	// other side knows that network, but not the one of our VPN, which may
	// even be the same as its own.
	for _, i := range c.Interfaces {
		if p, err := netip.ParsePrefix(i.Address); i.Type == "lan" && !i.Disabled && err == nil {
			d.Source = p.Addr()
			return
		}
	}
}

// siteOnly keeps what belongs to another site from ever leaving by WAN, for
// example while the tunnel is being set up.
func (g *gen) siteOnly() {
	var l []string
	for _, s := range sites(g.c) {
		l = append(l, s.Networks...)
	}
	if w := g.wans(); w != "" && len(l) > 0 {
		g.p("\t\toifname { %s } ip daddr { %s } counter drop comment \"only through the VPN\"", w, strings.Join(l, ", "))
	}
}

func (g *gen) siteInput() {
	for _, s := range sites(g.c) {
		if s.Admin {
			g.p("\t\tiifname %q ip saddr { %s } tcp dport %s counter accept", config.VPNDevice, strings.Join(s.Networks, ", "), adminPorts(g.c))
		}
	}
}

// siteForward says what the other sides may open. The way there is up to the
// rules of each LAN.
func (g *gen) siteForward() {
	for _, s := range sites(g.c) {
		var to []string
		for _, id := range s.Reach {
			if i := g.c.Iface(id); i != nil && !i.Disabled {
				to = append(to, fmt.Sprintf("%q", i.L3()))
			}
		}
		if len(to) > 0 {
			g.p("\t\tiifname %q ip saddr { %s } oifname { %s } counter accept comment \"site %s\"", config.VPNDevice, strings.Join(s.Networks, ", "), strings.Join(to, ", "), s.ID)
		}
	}
}

// VPNSite renders what the other side has to enter about this one, in
// WireGuard's own format. s is nil before the other side is known here.
func VPNSite(c *config.Config, s *config.Site, host string, res Resolver) (string, error) {
	pub, err := wg.PublicKey(c.VPN.PrivateKey)
	if err != nil {
		return "", err
	}
	if res == nil {
		res = func(string) []netip.Prefix { return nil }
	}
	g := &gen{c: c, res: res}
	var nets []string
	for _, i := range c.Interfaces {
		if i.Type != "lan" || i.Disabled {
			continue
		}
		for _, n := range g.ifacePrefixes(i) {
			if n.Addr().Is4() {
				nets = append(nets, n.Masked().String())
			}
		}
	}
	b := "[Peer]\nPublicKey = " + pub + "\n"
	if s != nil && s.Shared {
		b += "PresharedKey = " + s.SharedKey + "\n"
	}
	b += "AllowedIPs = " + strings.Join(nets, ", ") + "\n"
	if host != "" {
		b += "Endpoint = " + net.JoinHostPort(host, strconv.Itoa(c.VPN.EffectivePort())) + "\nPersistentKeepalive = 25\n"
	}
	return b, nil
}
