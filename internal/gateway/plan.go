package gateway

import (
	"fmt"
	"net/netip"
	"slices"
	"strconv"
	"strings"

	"aisense/internal/compile"
	"aisense/internal/config"
)

const (
	mainTable    = 254
	defaultTable = 100 // the way of everything no rule decides
	staticMetric = 77  // tells our static routes from those of others
)

func tableOf(id string) int { return defaultTable + compile.WayNumber(id) }

// ours reports whether a routing table belongs to AiSense.
func ours(t int) bool { return t >= defaultTable && t <= defaultTable+32+config.MaxGroups }

// hop is one way out of this machine.
type hop struct {
	via    string // "" when there is only one other end, as with PPPoE
	dev    string
	weight int
}

// way is what one WAN offers in one address family.
type way struct {
	hop
	id  string
	has bool // it has a default gateway
	up  bool // it works
	off bool // turned off or marked as down by the admin
}

// plan is how the kernel should route one address family. Routes and rules are
// written as the arguments of "ip", and compared as text.
type plan struct {
	tables map[int]string    // default route by table
	static map[string]string // way by destination
	rules  map[int]string    // by priority
	active []string          // WANs in use for the default way
	groups map[string][]string
}

func text(l []hop) string {
	one := func(h hop) string {
		s := ""
		if h.via != "" {
			s = "via " + h.via + " "
		}
		s += "dev " + h.dev
		if h.via != "" { // some providers give a gateway outside of the network of the address
			s += " onlink"
		}
		return s
	}
	if len(l) == 1 {
		return one(l[0])
	}
	var s []string
	for _, h := range l {
		s = append(s, fmt.Sprintf("nexthop %s weight %d", one(h), h.weight))
	}
	return strings.Join(s, " ")
}

const nowhere = "unreachable"

// tiers picks the members of the first tier in which any works.
func tiers(ways map[string]way, l []config.GroupMember) (hops []hop, ids []string) {
	for t := 1; t <= 100; t++ {
		for _, m := range l {
			if w, ok := ways[m.WAN]; ok && m.Tier == t && w.up && w.has {
				h := w.hop
				h.weight = max(m.Weight, 1)
				hops, ids = append(hops, h), append(ids, m.WAN)
			}
		}
		if len(hops) > 0 {
			return hops, ids
		}
	}
	return nil, nil
}

// makePlan decides everything for one address family. addrs are the addresses
// each WAN has.
func makePlan(c *config.Config, six bool, ways map[string]way, addrs map[string][]netip.Addr) plan {
	p := plan{tables: map[int]string{}, static: map[string]string{}, rules: map[int]string{}, groups: map[string][]string{}}
	for _, s := range c.Routing.Static {
		n, err := config.ParseAddress(s.Network)
		if err != nil || s.Disabled || n.Addr().Is6() != six {
			continue
		}
		dst := n.String()
		if n.IsSingleIP() {
			dst = n.Addr().String()
		}
		if w, ok := ways[s.Via]; !ok {
			p.static[dst] = "via " + s.Via
		} else if w.has {
			p.static[dst] = text([]hop{w.hop})
		}
	}
	if !c.MultiWAN() {
		return p
	}
	set := func(table int, l []hop) {
		if len(l) > 0 {
			p.tables[table] = text(l)
		}
	}
	// Networks this machine knows a way to come first, whatever a rule says.
	p.rules[1000] = "lookup main suppress_prefixlength 0"
	seen, prio := map[netip.Addr]bool{}, 1200
	var order []config.GroupMember
	for k, w := range c.WANs() {
		order = append(order, config.GroupMember{WAN: w.ID, Tier: k + 1})
		if x := ways[w.ID]; x.up && x.has {
			set(tableOf(w.ID), []hop{x.hop})
		}
		p.rules[1100+compile.WayNumber(w.ID)] = fmt.Sprintf("fwmark 0x%x/0x%x lookup %d", compile.Mark(w.ID), compile.MarkMask, tableOf(w.ID))
		for _, a := range addrs[w.ID] { // what this machine sends from an address of a WAN. After the marks: two providers may both give 192.168.1.2
			if !seen[a] && a.Is6() == six && prio < 1300 {
				seen[a] = true
				p.rules[prio] = fmt.Sprintf("from %s lookup %d", a, tableOf(w.ID))
				prio++
			}
		}
	}
	for _, g := range c.Routing.Groups {
		l, ids := tiers(ways, g.Members)
		set(tableOf(g.ID), l)
		p.groups[g.ID] = ids
		p.rules[1100+compile.WayNumber(g.ID)] = fmt.Sprintf("fwmark 0x%x/0x%x lookup %d", compile.Mark(g.ID), compile.MarkMask, tableOf(g.ID))
	}
	p.rules[1300] = fmt.Sprintf("fwmark 0x%x/0x%x unreachable", compile.MarkStrict, compile.MarkStrict)
	p.rules[1301] = "lookup " + strconv.Itoa(defaultTable)

	d := c.Routing.Default
	if w, ok := ways[d]; ok { // this one and no other, working or not
		if w.has && !w.off {
			set(defaultTable, []hop{w.hop})
			p.active = []string{d}
		} else {
			p.tables[defaultTable] = nowhere
		}
		return p
	}
	if g := c.GatewayGroup(d); g != nil {
		order = g.Members
	}
	l, ids := tiers(ways, order)
	if len(l) == 0 {
		// None answers. Perhaps only the monitored addresses are to blame, so
		// this is no reason to give up.
		slices.SortStableFunc(order, func(a, b config.GroupMember) int { return a.Tier - b.Tier })
		for _, m := range order {
			if w := ways[m.WAN]; w.has && !w.off {
				l, ids = []hop{w.hop}, []string{m.WAN}
				break
			}
		}
	}
	set(defaultTable, l)
	p.active = ids
	return p
}
