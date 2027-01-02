package compile

import (
	"net"
	"net/netip"
	"slices"
	"strings"
)

// A filtering plugin names devices whose DNS it answers itself, and devices
// that have no Internet now. Nothing here lets anything in from outside or
// changes what other devices may do.

// deviceMatches tells the devices of a list (MAC or IP addresses) in a packet.
// Anything else in the list is left out.
func deviceMatches(list []string) (out []string) {
	var macs, v4, v6 []string
	for _, d := range list {
		if a, err := netip.ParseAddr(d); err == nil && a.Zone() == "" {
			if a.Is4() {
				v4 = append(v4, a.String())
			} else {
				v6 = append(v6, a.String())
			}
		} else if m, err := net.ParseMAC(d); err == nil && len(m) == 6 {
			macs = append(macs, m.String())
		}
	}
	for _, x := range []struct {
		match string
		list  []string
	}{{"ether saddr", macs}, {"ip saddr", v4}, {"ip6 saddr", v6}} {
		if len(x.list) > 0 {
			slices.Sort(x.list)
			out = append(out, x.match+" { "+strings.Join(slices.Compact(x.list), ", ")+" }")
		}
	}
	return out
}

func (g *gen) filters() []Overlay {
	var out []Overlay
	for _, o := range g.overlays {
		if o.DNSPort > 0 && g.wans() != "" {
			out = append(out, o)
		}
	}
	return out
}

func (g *gen) filterChains() {
	wans := g.wans()
	for n, o := range g.filters() {
		if all := deviceMatches(o.Filtered); len(all) > 0 {
			g.p("\tchain filter_dns%d {\n\t\ttype nat hook prerouting priority dstnat - %d; policy accept;", n, 7+n)
			for _, m := range all {
				g.p("\t\tiifname != { %s } %s meta l4proto { tcp, udp } th dport 53 redirect to :%d", wans, m, o.DNSPort)
			}
			g.p("\t}")
		}
		cut, all := deviceMatches(o.Cut), deviceMatches(o.Filtered)
		if len(cut)+len(all) == 0 {
			continue
		}
		// Before the rules, and for connections that are open already, too.
		g.p("\tchain filter_cut%d {\n\t\ttype filter hook forward priority filter - %d; policy accept;", n, 8+n)
		for _, m := range cut {
			g.p("\t\toifname { %s } %s counter drop", wans, m)
		}
		for _, m := range all { // DNS over TLS goes round the filter
			g.p("\t\toifname { %s } %s meta l4proto { tcp, udp } th dport 853 counter drop", wans, m)
		}
		g.p("\t}")
	}
}

// filterInput lets in what was redirected to a filter, and nothing else to it.
func (g *gen) filterInput() {
	for _, o := range g.filters() {
		if len(deviceMatches(o.Filtered)) > 0 {
			g.p("\t\tct status dnat meta l4proto { tcp, udp } th dport %d accept", o.DNSPort)
		}
	}
}
