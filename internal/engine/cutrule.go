package engine

import (
	"net/netip"
	"strings"

	"aisense/internal/config"
	"aisense/internal/diag"
	"aisense/internal/trace"
)

// cutNew ends the open connections of the block rules that are new in c, or
// changed, and ask for it. e.mu is held, and the rules are already loaded.
func (e *Engine) cutNew(c, prev *config.Config) {
	now := e.now()
	on := func(c *config.Config, r config.Rule) bool {
		s := c.Schedule(r.Schedule)
		return r.Enabled && (s == nil || s.Active(now))
	}
	had := map[string]config.Rule{}
	if prev != nil {
		for _, r := range prev.Rules {
			if r.Cut && on(prev, r) {
				had[r.ID] = r
			}
		}
	}
	var x *config.Config
	var matches []diag.Match
	for _, r := range c.Rules {
		if !r.Cut || r.Action == "pass" || !on(c, r) {
			continue
		}
		if old, ok := had[r.ID]; ok && sameTraffic(old, r) {
			continue
		}
		if x == nil {
			x = e.expand(c) // names in aliases stand for addresses
		}
		if m, ok := cutMatch(x, r); ok {
			matches = append(matches, m)
		} else {
			trace.Warnf("the rule %q: what is open cannot be told apart, so nothing was cut", r.Description)
		}
	}
	if len(matches) == 0 {
		return
	}
	var own []netip.Addr
	for _, i := range c.Interfaces {
		if p, err := netip.ParsePrefix(i.Address); err == nil {
			own = append(own, p.Addr())
		}
	}
	n, err := diag.CutMatching(matches, own)
	if err != nil {
		trace.Errorf("ending the connections a new rule blocks: %v", err)
		return
	}
	trace.Detail("new block rules: %d connections ended", n)
}

func sameTraffic(a, b config.Rule) bool {
	return a.Interface == b.Interface && a.Proto == b.Proto && a.Family == b.Family && a.Src == b.Src && a.Dst == b.Dst &&
		a.SrcPort == b.SrcPort && a.DstPort == b.DstPort && a.SrcNot == b.SrcNot && a.DstNot == b.DstNot &&
		strings.Join(a.Ifaces, ",") == strings.Join(b.Ifaces, ",")
}

// cutMatch turns a rule into what to look for among the open connections. Not
// ok when that cannot be done exactly enough: nothing is cut rather than too much.
func cutMatch(c *config.Config, r config.Rule) (m diag.Match, ok bool) {
	switch r.Proto {
	case "tcp":
		m.Protos = []byte{6}
	case "udp":
		m.Protos = []byte{17}
	case "tcp/udp":
		m.Protos = []byte{6, 17}
	case "icmp":
		m.Protos = []byte{1, 58}
	}
	m.Family = r.Family
	// Where the rule counts: the networks of its interfaces. A WAN rule with an
	// address of its own for the source speaks of the Internet, which is in
	// none of them.
	all := r
	all.Src, all.SrcNot = "any", false
	src := func(e string) ([]netip.Prefix, bool) {
		if macs, is := config.ParseMACs(e); is && len(macs) > 0 {
			return nil, false
		}
		return c.Networks(e)
	}
	switch {
	case r.Src == "any" && !r.SrcNot:
		m.Src.Nets = sources(c, all)
	case r.SrcNot:
		n, found := src(r.Src)
		if !found {
			return m, false
		}
		m.Src.Nets, m.Src.Not = sources(c, all), n
	default:
		n, found := src(r.Src)
		if !found {
			return m, false
		}
		m.Src.Nets = n
	}
	if len(m.Src.Nets) == 0 {
		return m, false
	}
	switch {
	case r.Dst == "self": // connections to the firewall itself are never cut
		return m, false
	case r.Dst != "any" || r.DstNot:
		n, found := c.Networks(r.Dst)
		if !found || len(n) == 0 {
			return m, false
		}
		if r.DstNot {
			m.Dst.Not = n
		} else {
			m.Dst.Nets = n
		}
	}
	for _, p := range []struct {
		text string
		to   *[][2]uint16
	}{{r.SrcPort, &m.SrcPorts}, {r.DstPort, &m.DstPorts}} {
		text := p.text
		if name, is := strings.CutPrefix(text, "@"); is {
			text = ""
			for _, a := range c.Aliases {
				if a.Name == name {
					text = strings.Join(a.Values, ",")
				}
			}
		}
		if p.text == "" {
			continue
		}
		ranges, found := config.PortRanges(text)
		if !found {
			return m, false
		}
		*p.to = ranges
	}
	return m, true
}
