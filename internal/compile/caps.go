package compile

import (
	"fmt"
	"strings"

	"aisense/internal/config"
)

// The limits of one rule or port forward: what goes over them is dropped just
// before the line that would let it in.

func (g *gen) capSets() {
	set := func(id string, l config.Limits) {
		for _, f := range []string{"4", "6"} {
			kind := "ipv" + f + "_addr"
			if l.PerSource > 0 {
				g.p("\tset c_%s_%s {\n\t\ttype %s\n\t\tsize 65535\n\t\tflags dynamic\n\t}", id, f, kind)
			}
			if l.PerMinute > 0 {
				g.p("\tset n_%s_%s {\n\t\ttype %s\n\t\tsize 65535\n\t\tflags dynamic,timeout\n\t\ttimeout 2m\n\t}", id, f, kind)
			}
		}
	}
	for _, r := range g.c.Rules {
		if r.Enabled && r.Action == "pass" {
			set(r.ID, r.Limits)
		}
	}
	for _, f := range g.c.PortForwards {
		if f.Enabled {
			set(f.ID, f.Limits)
		}
	}
}

func (g *gen) capped(match, id string, l config.Limits) {
	if l.MaxConn > 0 {
		g.p("\t\t%sct state new ct count over %d counter drop comment \"cap:%s\"", pre(match), l.MaxConn, id)
	}
	if l.PerSource == 0 && l.PerMinute == 0 {
		return
	}
	for _, f := range []struct{ v, meta, saddr string }{{"4", "meta nfproto ipv4", "ip saddr"}, {"6", "meta nfproto ipv6", "ip6 saddr"}} {
		other := "meta nfproto ipv4"
		if f.v == "4" {
			other = "meta nfproto ipv6"
		}
		if strings.Contains(match, other) {
			continue
		}
		at := pre(match) + "ct state new "
		if !strings.Contains(match, f.meta) {
			at += f.meta + " "
		}
		add := func(set, what string) {
			g.p("%s", fmt.Sprintf("\t\t%sadd @%s_%s_%s { %s %s } counter drop comment \"cap:%s\"", at, set, id, f.v, f.saddr, what, id))
		}
		if l.PerSource > 0 {
			add("c", fmt.Sprintf("ct count over %d", l.PerSource))
		}
		if l.PerMinute > 0 {
			add("n", fmt.Sprintf("limit rate over %d/minute burst %d packets", l.PerMinute, l.PerMinute))
		}
	}
}
