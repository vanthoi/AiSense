package compile

import (
	"fmt"
	"net/netip"
	"strings"
)

// limits drops what goes over the speed set for a machine; TCP then slows down
// to it. Only traffic that passes through is counted, not that with this box.
func (g *gen) limits() {
	var sets, rules []string
	wans := []string{}
	for _, w := range g.c.WANs() {
		wans = append(wans, fmt.Sprintf("%q", w.L3()))
	}
	if len(wans) == 0 {
		return
	}
	lines := "{ " + strings.Join(wans, ", ") + " }"
	for _, l := range g.c.Limits {
		if l.Disabled {
			continue
		}
		nets, _ := g.c.Networks(l.Target)
		for _, way := range []struct {
			name, side, dev string
			mbit            float64
		}{{"down", "daddr", "iifname", l.Down}, {"up", "saddr", "oifname", l.Up}} {
			if way.mbit == 0 {
				continue
			}
			kb := int(way.mbit * 125) // kbytes/second
			rate := fmt.Sprintf("limit rate over %d kbytes/second burst %d kbytes", kb, max(kb/8, 64))
			for _, v6 := range []bool{false, true} {
				var list []string
				for _, p := range nets {
					if p.Addr().Is6() == v6 {
						list = append(list, p.String())
					}
				}
				if len(list) == 0 {
					continue
				}
				family, kind := "ip", "ipv4_addr"
				if v6 {
					family, kind = "ip6", "ipv6_addr"
				}
				match := fmt.Sprintf("%s %s %s %s %s { %s }", way.dev, lines, family, way.side, "", strings.Join(merge(list), ", "))
				match = strings.Replace(match, "  {", " {", 1)
				if l.Shared {
					rules = append(rules, fmt.Sprintf("%s %s counter drop", match, rate))
					continue
				}
				set := fmt.Sprintf("lim_%s_%s_%s", l.ID, way.name, family)
				sets = append(sets, fmt.Sprintf("\tset %s {\n\t\ttype %s\n\t\tsize 65535\n\t\tflags dynamic,timeout\n\t\ttimeout 1m\n\t}", set, kind))
				rules = append(rules, fmt.Sprintf("%s update @%s { %s %s %s } counter drop", match, set, family, way.side, rate))
			}
		}
	}
	if len(rules) == 0 {
		return
	}
	for _, s := range sets {
		g.p("%s", s)
	}
	g.p("\tchain speed {\n\t\ttype filter hook forward priority filter - 5; policy accept;")
	for _, r := range rules {
		g.p("\t\t%s", r)
	}
	g.p("\t}")
}

// merge drops networks that lie inside another one of the list, which nft
// refuses in one set.
func merge(list []string) []string {
	var out []string
	for i, s := range list {
		p := netip.MustParsePrefix(s)
		inside := false
		for j, o := range list {
			q := netip.MustParsePrefix(o)
			if i != j && q.Overlaps(p) && (q.Bits() < p.Bits() || q.Bits() == p.Bits() && j < i) {
				inside = true
			}
		}
		if !inside {
			out = append(out, s)
		}
	}
	return out
}
