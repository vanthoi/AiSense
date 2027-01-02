package engine

import (
	"net"
	"net/netip"
	"strings"
	"time"

	"aisense/internal/config"
	"aisense/internal/diag"
	"aisense/internal/trace"
)

// on reports whether a rule counts at now.
func on(c *config.Config, r config.Rule, now time.Time) bool {
	s := c.Schedule(r.Schedule)
	return r.Enabled && (s == nil || s.Active(now))
}

// revoked is what prev let through that c no longer does in the same way: pass
// rules and port forwards that are gone, off or changed, and the addresses of
// devices of a VPN that lost a right.
func revoked(prev, c *config.Config, now time.Time) (rules []config.Rule, forwards []config.PortForward, from []netip.Prefix) {
	passes := map[string]config.Rule{}
	for _, r := range c.Rules {
		if r.Action == "pass" && on(c, r, now) {
			passes[r.ID] = r
		}
	}
	for _, r := range prev.Rules {
		if r.Action != "pass" || r.Out || !on(prev, r, now) {
			continue
		}
		if n, ok := passes[r.ID]; !ok || !sameTraffic(r, n) {
			rules = append(rules, r)
		}
	}
	// What a forward lets through, without what only describes it.
	key := func(f config.PortForward) string {
		return strings.Join([]string{f.Interface, f.Proto, f.Src, f.Port, f.Target, f.TargetPort, f.To}, "\x00")
	}
	kept := map[string]string{}
	for _, f := range c.PortForwards {
		if f.Enabled {
			kept[f.ID] = key(f)
		}
	}
	for _, f := range prev.PortForwards {
		if f.Enabled && kept[f.ID] != key(f) {
			forwards = append(forwards, f)
		}
	}
	had, has := vpnRights(prev), vpnRights(c)
	for right, addrs := range had {
		if _, ok := has[right]; !ok {
			from = append(from, addrs...)
		}
	}
	return rules, forwards, from
}

// vpnRights are the devices and users of the VPNs that are let in, by what they
// may do, with their addresses.
func vpnRights(c *config.Config) map[string][]netip.Prefix {
	out := map[string][]netip.Prefix{}
	add := func(key string, addrs ...string) {
		for _, a := range addrs {
			if x, err := netip.ParseAddr(a); err == nil {
				out[key] = append(out[key], netip.PrefixFrom(x, x.BitLen()))
			}
		}
	}
	if c.VPN.Enabled {
		for _, p := range c.VPN.Peers {
			if !p.Disabled {
				six := ""
				if a, ok := c.VPN.PeerIP6(p); ok {
					six = a.String()
				}
				add("wg "+p.ID+" "+p.Access+" "+p.IP+" "+six, p.IP, six)
			}
		}
	}
	if c.OpenVPN.Enabled {
		for _, u := range c.OpenVPN.Users {
			if !u.Disabled {
				six := ""
				if a, ok := c.OpenVPN.UserIP6(u); ok {
					six = a.String()
				}
				add("ovpn "+u.ID+" "+u.Access+" "+u.IP+" "+six, u.IP, six)
			}
		}
	}
	return out
}

// forwardMatch is what came in by a port forward.
func forwardMatch(c *config.Config, f config.PortForward) (m diag.Match, ok bool) {
	switch f.Proto {
	case "tcp":
		m.Protos = []byte{6}
	case "udp":
		m.Protos = []byte{17}
	default:
		m.Protos = []byte{6, 17}
	}
	n, found := c.Networks(f.Target)
	if !found || len(n) == 0 {
		return m, false
	}
	m.Dst.Nets = n
	port := f.TargetPort
	if port == "" {
		port = f.Port
	}
	if name, is := strings.CutPrefix(port, "@"); is {
		port = ""
		for _, a := range c.Aliases {
			if a.Name == name {
				port = strings.Join(a.Values, ",")
			}
		}
	}
	m.DstPorts, ok = config.PortRanges(port)
	return m, ok
}

// cutNew ends the open connections that the change from prev to c takes the
// permission of: block rules that are new or changed and ask for it, and what
// revoked lists. e.mu is held, and the rules are already loaded.
func (e *Engine) cutNew(c, prev *config.Config) {
	if prev == nil {
		return
	}
	now := e.now()
	had := map[string]config.Rule{}
	for _, r := range prev.Rules {
		if r.Cut && on(prev, r, now) {
			had[r.ID] = r
		}
	}
	var matches []diag.Match
	add := func(x *config.Config, r config.Rule) {
		if m, ok := cutMatch(x, r); ok {
			matches = append(matches, m)
		} else {
			trace.Warnf("the rule %q: what is open cannot be told apart, so nothing was cut", r.Description)
		}
	}
	var x *config.Config
	for _, r := range c.Rules {
		if !r.Cut || r.Action == "pass" || !on(c, r, now) {
			continue
		}
		if old, ok := had[r.ID]; ok && sameTraffic(old, r) {
			continue
		}
		if x == nil {
			x = e.expand(c) // names in aliases stand for addresses
		}
		add(x, r)
	}
	rules, forwards, from := revoked(prev, c, now)
	if len(rules)+len(forwards) > 0 {
		old := e.expand(prev) // what was let through, as it was then
		for _, r := range rules {
			add(old, r)
		}
		for _, f := range forwards {
			if m, ok := forwardMatch(old, f); ok {
				matches = append(matches, m)
			} else {
				trace.Warnf("the port forward %q: what is open cannot be told apart, so nothing was cut", f.Description)
			}
		}
	}
	if len(from) > 0 {
		matches = append(matches, diag.Match{Src: diag.End{Nets: from}})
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
	n, err := diag.CutMatching(matches, append(own, machineAddrs()...))
	if err != nil {
		trace.Errorf("ending the connections that are no longer allowed: %v", err)
		return
	}
	trace.Detail("the rules changed: %d connections ended", n)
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
	fromWAN := false
	if i := c.Iface(r.Interface); i != nil && i.Type == "wan" && r.Src == "any" && !r.SrcNot {
		fromWAN, m.Src.Nets = true, nil
	}
	if len(m.Src.Nets) == 0 && !fromWAN {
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
	if fromWAN && len(m.Dst.Nets) == 0 {
		return m, false
	}
	return m, true
}

// machineAddrs are all addresses of this machine now, also those it was given.
func machineAddrs() []netip.Addr {
	var out []netip.Addr
	l, _ := net.InterfaceAddrs()
	for _, a := range l {
		if p, err := netip.ParsePrefix(a.String()); err == nil {
			out = append(out, p.Addr())
		}
	}
	return out
}

// linkNets6 are the public IPv6 networks of a card, such as a delegated one,
// which the settings do not name.
var linkNets6 = func(dev string) []netip.Prefix {
	i, err := net.InterfaceByName(dev)
	if err != nil {
		return nil
	}
	l, _ := i.Addrs()
	var out []netip.Prefix
	for _, a := range l {
		if p, err := netip.ParsePrefix(a.String()); err == nil && p.Addr().Is6() && p.Addr().IsGlobalUnicast() {
			out = append(out, p.Masked())
		}
	}
	return out
}
