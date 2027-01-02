package compile

import (
	"fmt"
	"net/netip"
	"strings"
)

// Rules for devices that are guests or blocked. They only drop, before the
// rules of the owner and for connections that are open already, too.

// guestZone is the card of the guest network, or "" without one.
func (g *gen) guestZone() string {
	if i := g.c.Iface(g.c.Guests.Zone); g.c.Guests.Zone != "" && i != nil && !i.Disabled {
		return i.L3()
	}
	return ""
}

// guestPass lets a guest network made for guests out. It comes after the rules of the owner,
// and what a guest may not do was dropped before this is reached.
func (g *gen) guestPass() {
	if z := g.guestZone(); z != "" && g.c.Guests.Made {
		g.p("\t\tiifname %q counter accept comment \"guest network\"", z)
	}
}

func (g *gen) guestChains() {
	x := g.c.Guests
	zone := g.guestZone()
	if !x.Enabled && zone == "" {
		return
	}
	guests, blocked := deviceMatches(x.Members), deviceMatches(x.Blocked)
	all := ""
	if zone != "" {
		all = fmt.Sprintf("iifname %q", zone)
		guests = append(guests, all)
	}
	if len(guests)+len(blocked) == 0 {
		return
	}
	wans := g.wans()
	var v4, v6, own4, own6 []string
	for _, a := range x.Addresses {
		if ip, err := netip.ParseAddr(a); err == nil && ip.Zone() == "" {
			if ip.Is4() {
				v4 = append(v4, ip.String())
			} else {
				v6 = append(v6, ip.String())
			}
		}
	}
	for _, e := range x.Except {
		if strings.Contains(e, ":") {
			own6 = append(own6, e)
		} else {
			own4 = append(own4, e)
		}
	}
	rate := x.Rate * 125 // kbytes a second
	limited := rate > 0 && len(guests) > 0 && wans != ""
	if limited {
		for _, s := range [][2]string{{"guest_up", "ether_addr"}, {"guest_down4", "ipv4_addr"}, {"guest_down6", "ipv6_addr"}} {
			g.p("\tset %s {\n\t\ttype %s\n\t\tsize 4096\n\t\tflags dynamic\n\t}", s[0], s[1])
		}
	}

	g.p("\tchain guest_input {\n\t\ttype filter hook input priority filter - 6; policy accept;")
	for _, m := range blocked { // an address is still given, so that the device can be seen
		g.p("\t\t%s udp dport { 67, 547 } return", m)
		g.p("\t\t%s icmpv6 type { nd-neighbor-solicit, nd-neighbor-advert, nd-router-solicit } return", m)
		g.p("\t\t%s counter drop", m)
	}
	for _, m := range guests { // never the admin page or SSH
		g.p("\t\t%s tcp dport %s counter drop", m, adminPorts(g.c))
	}
	g.p("\t}")

	g.p("\tchain guest_forward {\n\t\ttype filter hook forward priority filter - 6; policy accept;")
	for _, m := range blocked {
		g.p("\t\t%s counter drop", m)
	}
	// Own networks: everything that does not leave by WAN.
	keep := []string{}
	if wans != "" {
		keep = append(keep, wans)
	}
	for _, id := range x.Networks {
		if i := g.c.Iface(id); i != nil && !i.Disabled {
			keep = append(keep, `"`+i.L3()+`"`)
		}
	}
	for _, m := range guests {
		if len(own4) > 0 {
			g.p("\t\t%s ip daddr { %s } return", m, strings.Join(own4, ", "))
		}
		if len(own6) > 0 {
			g.p("\t\t%s ip6 daddr { %s } return", m, strings.Join(own6, ", "))
		}
		if len(keep) > 0 {
			g.p("\t\t%s oifname != { %s } counter drop", m, strings.Join(keep, ", "))
		} else {
			g.p("\t\t%s counter drop", m)
		}
		if len(x.Networks) == 0 { // a tunnel that leaves by WAN is not the Internet
			g.p("\t\t%s rt ipsec exists counter drop", m)
		}
		if wans == "" {
			continue
		}
		if x.NoInternet || x.Off {
			g.p("\t\toifname { %s } %s counter drop", wans, m)
		} else if ports, err := x.PortList(); err == nil && len(ports) > 0 {
			g.p("\t\toifname { %s } %s meta l4proto { tcp, udp } th dport != { %s } counter drop", wans, m, strings.Join(ports, ", "))
		}
		if limited && (m == all || strings.HasPrefix(m, "ether")) {
			g.p("\t\toifname { %s } %s update @guest_up { ether saddr limit rate over %d kbytes/second burst %d kbytes } counter drop", wans, m, rate, rate)
		}
	}
	other := "" // not counted twice
	if limited && zone != "" {
		other = fmt.Sprintf("oifname != %q ", zone)
		for _, f := range []struct{ set, ip string }{{"guest_down4", "ip"}, {"guest_down6", "ip6"}} {
			g.p("\t\tiifname { %s } oifname %q update @%s { %s daddr limit rate over %d kbytes/second burst %d kbytes } counter drop", wans, zone, f.set, f.ip, rate, rate)
		}
	}
	if limited && len(v4) > 0 {
		g.p("\t\tiifname { %s } "+other+"ip daddr { %s } update @guest_down4 { ip daddr limit rate over %d kbytes/second burst %d kbytes } counter drop", wans, strings.Join(v4, ", "), rate, rate)
	}
	if limited && len(v6) > 0 {
		g.p("\t\tiifname { %s } "+other+"ip6 daddr { %s } update @guest_down6 { ip6 daddr limit rate over %d kbytes/second burst %d kbytes } counter drop", wans, strings.Join(v6, ", "), rate, rate)
	}
	g.p("\t}")
}
