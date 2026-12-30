package compile

import (
	"fmt"
	"net/netip"
	"regexp"
	"slices"
	"strings"
)

// Overlay is the tunnel card of a plugin, such as that of Tailscale, and how
// far what comes through it may go. Who is on the other end is decided by the
// service that runs the tunnel.
type Overlay struct {
	Device               string
	Admin, LAN, Internet bool
	// Cards limits LAN to these; the lan* cards when none are named.
	Cards []string
	// A routing plugin has no tunnel card. OSPF is let in on these cards, BGP
	// from these neighbours.
	OSPF []string
	BGP  []netip.Addr
}

// Only names such tunnels really have: a plugin must not be able to name a
// network card and open it up.
var overlayDevice = regexp.MustCompile(`^(tailscale|zt|wt|nb)[a-z0-9]{1,8}$`)

// OverlayName says whether a plugin may use this device name.
func OverlayName(s string) bool { return overlayDevice.MatchString(s) && len(s) <= 15 }

// usable drops overlays that are not, or that are cards of the configuration.
func (g *gen) usable() (out []Overlay) {
	for _, o := range g.overlays {
		taken := false
		for _, i := range g.c.Interfaces {
			taken = taken || i.Device == o.Device || i.L3() == o.Device
		}
		if !taken && OverlayName(o.Device) {
			out = append(out, o)
		}
	}
	return out
}

// routingInput lets in what routers send to each other.
func (g *gen) routingInput() {
	for _, o := range g.overlays {
		var cards []string
		for _, i := range g.c.Interfaces {
			dev := i.L3()
			// None named: the LAN, as the setting shows it.
			if !i.Disabled && (slices.Contains(o.OSPF, dev) || o.OSPF != nil && len(o.OSPF) == 0 && i.ID == "lan") {
				cards = append(cards, dev)
			}
		}
		if len(cards) > 0 {
			g.p("\t\tiifname { %s } meta l4proto 89 counter accept comment \"ospf\"", quoted(cards))
		}
		for _, a := range o.BGP {
			fam := "ip"
			if a.Is6() {
				fam = "ip6"
			}
			// Either side may start the session.
			g.p("\t\t%s saddr %s tcp dport 179 counter accept comment \"bgp\"", fam, a)
		}
	}
}

func (g *gen) overlayInput() {
	g.routingInput()
	for _, o := range g.usable() {
		g.p("\t\tiifname %q icmp type echo-request accept", o.Device)
		g.p("\t\tiifname %q icmpv6 type echo-request accept", o.Device)
		if o.Admin {
			g.p("\t\tiifname %q tcp dport %s counter accept", o.Device, adminPorts(g.c))
		}
	}
}

func (g *gen) overlayForward() {
	for _, o := range g.usable() {
		var inside, outside []string
		for _, i := range g.c.Interfaces {
			switch dev := i.L3(); {
			case i.Disabled:
			case i.Type == "wan":
				outside = append(outside, fmt.Sprintf("%q", dev))
			// Only what is shared: the management card stays out unless chosen.
			case slices.Contains(o.Cards, dev) || len(o.Cards) == 0 && i.ID == "lan":
				inside = append(inside, fmt.Sprintf("%q", dev))
			}
		}
		if o.LAN && len(inside) > 0 {
			g.p("\t\tiifname %q oifname { %s } counter accept comment \"overlay\"", o.Device, strings.Join(inside, ", "))
		}
		if o.Internet && len(outside) > 0 {
			g.p("\t\tiifname %q oifname { %s } counter accept comment \"overlay\"", o.Device, strings.Join(outside, ", "))
		}
	}
}
