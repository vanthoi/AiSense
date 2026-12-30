package compile

import (
	"fmt"
	"net/netip"
	"strings"

	"aisense/internal/config"
)

// inside are the interfaces whose machines reflection is for.
func inside(c *config.Config) []string {
	var l []string
	for _, i := range c.Interfaces {
		if i.Type != "wan" && !i.Disabled {
			l = append(l, i.L3())
		}
	}
	return l
}

func quoted(devs []string) string {
	q := make([]string, len(devs))
	for k, d := range devs {
		q[k] = fmt.Sprintf("%q", d)
	}
	return strings.Join(q, ", ")
}

// oneToOne sends what comes to an external address to its machine.
func (g *gen) oneToOne() {
	for _, o := range g.c.NAT.OneToOne {
		if !o.Enabled {
			continue
		}
		devs := []string{g.c.Iface(o.Interface).L3()}
		if o.Reflection {
			devs = append(devs, inside(g.c)...)
		}
		g.p("\t\tiifname { %s } ip daddr %s counter dnat ip to %s comment \"o:%s\"", quoted(devs), o.External, o.Internal, o.ID)
	}
}

// reflect opens a port forward to the machines inside: the same address, seen
// from the other side.
func (g *gen) reflect(f config.PortForward, to string) {
	l := inside(g.c)
	if !f.Reflection || len(l) == 0 {
		return
	}
	// Without a virtual IP: any address of AiSense but the one of the network
	// asking, so its own pages stay reachable on the same port.
	at := "fib daddr type local fib daddr . iif type != local ip daddr != " + config.BlockIP
	if f.To != "" {
		at = "ip daddr " + f.To
	}
	for _, pr := range protos(f.Proto) {
		g.p("\t\tiifname { %s } %s meta nfproto ipv4 %s dport %s counter dnat ip to %s comment \"f:%s\"", quoted(l), at, pr, f.Port, to, f.ID)
	}
}

// reflectForward lets reflected connections through to the machine.
func (g *gen) reflectForward(f config.PortForward, proto, port string) {
	if l := inside(g.c); f.Reflection && len(l) > 0 {
		g.p("\t\tiifname { %s } ct status dnat ip daddr %s %s dport %s accept", quoted(l), f.Target, proto, port)
	}
}

// hairpin answers the case of the machine asking being in the same network as
// the one answering: the answer must come back through AiSense.
func (g *gen) hairpin() {
	var targets []string
	for _, f := range g.c.PortForwards {
		if f.Enabled && f.Reflection {
			targets = append(targets, f.Target)
		}
	}
	for _, o := range g.c.NAT.OneToOne {
		if o.Enabled && o.Reflection {
			targets = append(targets, o.Internal)
		}
	}
	done := map[string]bool{}
	for _, t := range targets {
		a, err := netip.ParseAddr(t)
		if err != nil || done[t] {
			continue
		}
		done[t] = true
		for _, i := range g.c.Interfaces {
			if p, err := netip.ParsePrefix(i.Address); err == nil && i.Type != "wan" && i.Mode == "static" && p.Contains(a) {
				g.p("\t\toifname %q ct status dnat ip saddr %s ip daddr %s masquerade comment \"hairpin\"", i.L3(), p.Masked(), t)
			}
		}
	}
}

// outbound translates what leaves through a WAN: the 1:1 addresses, the own
// rules, then the automatic translation, as the mode says.
func (g *gen) outbound() {
	mode := g.c.NAT.Outbound
	for _, o := range g.c.NAT.OneToOne {
		if o.Enabled {
			g.p("\t\toifname %q ip saddr %s snat ip to %s comment \"o:%s\"", g.c.Iface(o.Interface).L3(), o.Internal, o.External, o.ID)
		}
	}
	if mode != "hybrid" && mode != "manual" {
		return
	}
	for _, o := range g.c.NAT.Rules {
		if !o.Enabled {
			continue
		}
		do := "masquerade"
		switch {
		case o.NoNAT:
			do = "accept"
		case o.To != "":
			do = "snat ip to " + o.To
		}
		for _, src := range g.match("saddr", o.Src, config.V4) {
			for _, dst := range g.match("daddr", o.Dst, config.V4) {
				match := strings.TrimSpace(strings.Join([]string{src, dst}, " "))
				g.p("\t\toifname %q meta nfproto ipv4%s %s", g.c.Iface(o.Interface).L3(), sp(match), fmt.Sprintf("%s comment \"n:%s\"", do, o.ID))
			}
		}
	}
}
