package compile

import (
	"fmt"
	"net/netip"
	"regexp"
	"slices"
	"strings"

	"aisense/internal/config"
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
	// An intrusion prevention plugin decides about what is passed on through
	// these cards; the lan* ones when none are named. No tunnel card then.
	IPS    bool
	Queues int
	// Start: only the start of each connection is inspected; the program marks
	// a connection that it needs no more of.
	Start bool
	// A filtering plugin answers the DNS of the Filtered devices on DNSPort,
	// and the Cut ones have no Internet. Devices are MAC or IP addresses. No
	// tunnel card then.
	DNSPort       int
	Filtered, Cut []string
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

// Marks on packets and connections between the rules and an intrusion
// prevention, outside the bits that choose a WAN.
const (
	ipsSeen = 0x10000000 // decided on, and gone through the chain once more
	ipsDone = 0x20000000 // nothing more of this connection is wanted
)

// InlineCards are the cards whose traffic an intrusion prevention inspects.
func InlineCards(c *config.Config, o Overlay) (cards []string) {
	for _, i := range c.Interfaces {
		if i.Disabled {
			continue
		}
		named := slices.Contains(o.Cards, i.Device) || slices.Contains(o.Cards, i.L3())
		if named || len(o.Cards) == 0 && strings.HasPrefix(i.ID, "lan") {
			cards = append(cards, i.L3())
		}
	}
	return cards
}

// inline hands what the rules let through to the program that inspects it. The
// chain runs after the filter, so dropped packets never get there. The set of
// cards is empty until that program is ready, and emptied again by itself when
// it stops answering: a plugin that fails must not cut the network.
func (g *gen) inline() {
	for _, o := range g.overlays {
		if !o.IPS || len(InlineCards(g.c, o)) == 0 {
			continue
		}
		to, flags := "0", "bypass"
		if o.Queues > 1 {
			to, flags = fmt.Sprintf("0-%d", o.Queues-1), "bypass,fanout"
		}
		g.p("\tset ips_gate {\n\t\ttype ifname\n\t\tflags timeout\n\t}")
		g.p("\tchain ips {\n\t\ttype filter hook forward priority filter + 10; policy accept;")
		if o.Start {
			g.p("\t\tct mark & 0x%08x != 0 accept", ipsDone)
			g.p("\t\tmeta mark & 0x%08x != 0 ct mark set ct mark | 0x%08x accept", ipsDone, ipsDone)
			g.p("\t\tmeta mark & 0x%08x != 0 accept", ipsSeen)
		}
		// One of the two matches a packet; its verdict ends the chain.
		g.p("\t\tiifname @ips_gate counter queue flags %s to %s", flags, to)
		g.p("\t\toifname @ips_gate counter queue flags %s to %s", flags, to)
		g.p("\t}")
		return // one program can hold the queue
	}
}
