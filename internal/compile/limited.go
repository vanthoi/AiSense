package compile

import (
	"slices"
	"strings"

	"aisense/internal/config"
)

// Machines that reach only chosen places of the Internet. Their new
// connections to it go through a chain of their own: what is allowed returns to
// the ordinary rules, the rest is dropped. Nothing here lets anything in.
//
// The addresses behind allowed names are put in the "zd_" sets by dnsmasq as it
// answers, so that a name covers what is below it and follows its changes.

func (g *gen) limitedOn() (out []config.Limited) {
	for _, l := range g.c.Limited {
		if l.Enabled {
			out = append(out, l)
		}
	}
	return out
}

// machines splits the entries of one into how a packet tells them.
func limitedMachines(l config.Limited) (macs, v4, v6 []string) {
	for _, m := range l.Machines {
		mac, p, ok := config.Machine(m)
		switch {
		case !ok:
		case mac != "":
			macs = append(macs, mac)
		case p.Addr().Is4():
			v4 = append(v4, p.String())
		default:
			v6 = append(v6, p.String())
		}
	}
	return macs, v4, v6
}

func limitedNames(l config.Limited) (names []string) {
	for _, v := range l.Allow {
		if _, ok := config.AllowedAddress(v); !ok {
			names = append(names, strings.ToLower(strings.TrimSuffix(v, ".")))
		}
	}
	return names
}

func limitedAddresses(l config.Limited) (v4, v6 []string) {
	for _, v := range l.Allow {
		if p, ok := config.AllowedAddress(v); ok {
			if p.Addr().Is4() {
				v4 = append(v4, p.String())
			} else {
				v6 = append(v6, p.String())
			}
		}
	}
	return v4, v6
}

// LimitedSets are the sets that fill as names are answered.
func LimitedSets(c *config.Config) (out []string) {
	for _, l := range c.Limited {
		if l.Enabled && len(limitedNames(l)) > 0 {
			out = append(out, "zd_"+l.ID+"_4", "zd_"+l.ID+"_6")
		}
	}
	return out
}

func (g *gen) limitedSets() {
	for _, l := range g.limitedOn() {
		v4, v6 := limitedAddresses(l)
		for _, f := range []struct {
			v, typ string
			list   []string
		}{{"4", "ipv4_addr", v4}, {"6", "ipv6_addr", v6}} {
			if len(f.list) > 0 {
				g.p("\tset za_%s_%s {\n\t\ttype %s\n\t\tflags interval\n\t\tauto-merge\n\t\telements = { %s }\n\t}", l.ID, f.v, f.typ, strings.Join(f.list, ", "))
			}
			if len(limitedNames(l)) > 0 {
				g.p("\tset zd_%s_%s {\n\t\ttype %s\n\t\tsize 65535\n\t\tflags timeout\n\t\ttimeout 7d\n\t}", l.ID, f.v, f.typ)
			}
		}
	}
}

// limitedJumps stands in front of every rule that lets something out.
func (g *gen) limitedJumps() {
	wans := g.wans()
	if wans == "" {
		return
	}
	for _, l := range g.limitedOn() {
		macs, v4, v6 := limitedMachines(l)
		for _, m := range []struct {
			match string
			list  []string
		}{{"ether saddr", macs}, {"ip saddr", v4}, {"ip6 saddr", v6}} {
			if len(m.list) > 0 {
				g.p("\t\toifname { %s } %s { %s } ct state new jump zl_%s", wans, m.match, strings.Join(slices.Compact(slices.Sorted(slices.Values(m.list))), ", "), l.ID)
			}
		}
	}
}

func (g *gen) limitedChains() {
	for _, l := range g.limitedOn() {
		g.p("\tchain zl_%s {", l.ID)
		g.p("\t\trt ipsec exists return") // leaves by a WAN, but to a network of yours
		v4, v6 := limitedAddresses(l)
		var sets []string
		if len(v4) > 0 {
			sets = append(sets, "ip daddr @za_"+l.ID+"_4")
		}
		if len(v6) > 0 {
			sets = append(sets, "ip6 daddr @za_"+l.ID+"_6")
		}
		if len(limitedNames(l)) > 0 {
			sets = append(sets, "ip daddr @zd_"+l.ID+"_4", "ip6 daddr @zd_"+l.ID+"_6")
		}
		for _, s := range sets {
			if l.Ports == "" {
				g.p("\t\t%s return", s)
				continue
			}
			g.p("\t\t%s meta l4proto { tcp, udp } th dport %s return", s, ports(l.Ports))
		}
		verb := "block"
		if l.Watch {
			verb = "pass"
		}
		g.p("\t\tlimit rate 50/second burst 100 packets log prefix \"%s%s:lim_%s:\" group %d", LogPrefix, verb, l.ID, LogGroup)
		if !l.Watch {
			g.p("\t\tcounter drop")
		}
		g.p("\t}")
	}
}

// limitedDNS tells dnsmasq which sets the addresses of each name go into. It
// uses the most specific line for a name, so that line carries the sets of
// every entry that allows it or a name above it.
func limitedDNS(c *config.Config) (out []string) {
	sets := map[string][]string{}
	for _, l := range c.Limited {
		if l.Enabled {
			for _, n := range limitedNames(l) {
				sets[n] = append(sets[n], l.ID)
			}
		}
	}
	var names []string
	for n := range sets {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		var ids []string
		for above := n; above != ""; {
			ids = append(ids, sets[above]...)
			_, above, _ = strings.Cut(above, ".")
		}
		slices.Sort(ids)
		var to []string
		for _, id := range slices.Compact(ids) {
			to = append(to, "4#"+strings.ReplaceAll(Table, " ", "#")+"#zd_"+id+"_4", "6#"+strings.ReplaceAll(Table, " ", "#")+"#zd_"+id+"_6")
		}
		out = append(out, "nftset=/"+n+"/"+strings.Join(to, ","))
	}
	if len(out) > 0 {
		// An address is added when it is asked of the server above, not when it
		// comes from the cache: do not keep answers for days.
		out = append(out, "max-cache-ttl=3600")
	}
	return out
}
