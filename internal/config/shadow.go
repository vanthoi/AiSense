package config

import (
	"net/netip"
	"slices"
	"strconv"
	"strings"
)

// Shadowed lists the rules that can never apply: a rule that is looked at
// earlier already matches everything they match. The key is the rule, the value
// the one in front of it. Only what is certain is listed: several rules that
// cover a later one together, and aliases that merely contain each other, are
// not noticed.
func (c *Config) Shadowed() map[string]string {
	// The order in which the rules are looked at: floating ones, then those of
	// groups, then those of the interfaces. A stable sort keeps their own order.
	level := func(r Rule) int {
		switch {
		case r.Interface == Floating:
			return 0
		case c.Group(r.Interface) != nil:
			return 1
		}
		return 2
	}
	rules := slices.Clone(c.Rules)
	slices.SortStableFunc(rules, func(a, b Rule) int { return level(a) - level(b) })
	out := map[string]string{}
	for k, b := range rules {
		if !b.Enabled || b.Gateway != "" { // the way it takes is chosen elsewhere
			continue
		}
		for _, a := range rules[:k] {
			if a.Enabled && c.covers(a, b) {
				out[b.ID] = a.ID
				break
			}
		}
	}
	return out
}

// covers says whether everything b matches is matched by a.
func (c *Config) covers(a, b Rule) bool {
	return c.coversPlace(a, b) &&
		(a.Schedule == "" || a.Schedule == b.Schedule) &&
		(a.Family == "" || a.Family == b.Family) &&
		(a.Proto == "any" || a.Proto == b.Proto || a.Proto == "tcp/udp" && (b.Proto == "tcp" || b.Proto == "udp")) &&
		c.coversEnd(a.Src, a.SrcNot, b.Src, b.SrcNot) && c.coversEnd(a.Dst, a.DstNot, b.Dst, b.DstNot) &&
		coversPorts(a.SrcPort, b.SrcPort) && coversPorts(a.DstPort, b.DstPort)
}

// coversPlace: whether a is looked at for all the traffic b is looked at for.
func (c *Config) coversPlace(a, b Rule) bool {
	if a.Interface == Floating {
		if a.Out {
			return b.Interface == Floating && b.Out && within(b.Ifaces, a.Ifaces)
		}
		if len(a.Ifaces) == 0 {
			return !(b.Interface == Floating && b.Out)
		}
		switch g := c.Group(b.Interface); {
		case b.Interface == Floating:
			return !b.Out && within(b.Ifaces, a.Ifaces)
		case g != nil:
			return within(g.Members, a.Ifaces)
		}
		return slices.Contains(a.Ifaces, b.Interface)
	}
	if a.Interface == b.Interface {
		return true
	}
	g := c.Group(a.Interface)
	return g != nil && slices.Contains(g.Members, b.Interface)
}

// within: every one of some is in all; an empty list stands for every interface.
func within(some, all []string) bool {
	if len(all) == 0 {
		return true
	}
	return len(some) > 0 && !slices.ContainsFunc(some, func(s string) bool { return !slices.Contains(all, s) })
}

func (c *Config) coversEnd(a string, aNot bool, b string, bNot bool) bool {
	if a == "any" && !aNot {
		return true
	}
	if a == b && aNot == bNot {
		return true
	}
	if aNot || bNot {
		return false
	}
	// An address or network typed in lies in another one, or in the network of
	// an interface whose address is fixed.
	var outer []netip.Prefix
	if x, ok := prefix(a); ok {
		outer = []netip.Prefix{x}
	} else if strings.HasSuffix(a, ":net") {
		outer, _ = c.Networks(a)
	}
	y, ok := prefix(b)
	return ok && slices.ContainsFunc(outer, func(x netip.Prefix) bool { return x.Bits() <= y.Bits() && x.Contains(y.Addr()) })
}

func prefix(s string) (netip.Prefix, bool) {
	if p, err := netip.ParsePrefix(s); err == nil {
		return p.Masked(), true
	}
	if a, err := netip.ParseAddr(s); err == nil {
		return netip.PrefixFrom(a, a.BitLen()), true
	}
	return netip.Prefix{}, false
}

// PortRanges reads "80,443,1000-2000"; not ok for anything else.
func PortRanges(s string) (out [][2]uint16, ok bool) {
	for _, p := range strings.Split(s, ",") {
		from, to, isRange := strings.Cut(strings.TrimSpace(p), "-")
		if !isRange {
			to = from
		}
		a, err1 := strconv.ParseUint(from, 10, 16)
		b, err2 := strconv.ParseUint(to, 10, 16)
		if err1 != nil || err2 != nil || a > b {
			return nil, false
		}
		out = append(out, [2]uint16{uint16(a), uint16(b)})
	}
	return out, true
}

func coversPorts(a, b string) bool {
	if a == "" || a == b {
		return true
	}
	x, okx := PortRanges(a)
	y, oky := PortRanges(b)
	return b != "" && okx && oky && !slices.ContainsFunc(y, func(r [2]uint16) bool {
		return !slices.ContainsFunc(x, func(w [2]uint16) bool { return w[0] <= r[0] && r[1] <= w[1] })
	})
}
