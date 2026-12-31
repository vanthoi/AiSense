package compile

import (
	"slices"
	"strings"

	"aisense/internal/config"
)

// adminOnly closes SSH and the web page to every address that is not listed.
// It stands before everything that lets in, the anti-lockout rule and open
// connections included, so that no rule of a person or of ours gets round it.
func (g *gen) adminOnly() {
	if len(g.c.Web.Allow) == 0 {
		return
	}
	list := slices.Clone(g.c.Web.Allow)
	// The other firewall of a pair signs in to copy settings and to say it is there.
	if g.c.HA.Enabled && g.c.HA.Peer != "" {
		list = append(list, g.c.HA.Peer)
	}
	v4, v6 := split(aliasPrefixes(config.Alias{Values: list}))
	for _, f := range []struct {
		match, none string
		set         []string
	}{{"ip saddr", "meta nfproto ipv4", v4}, {"ip6 saddr", "meta nfproto ipv6", v6}} {
		who := f.none
		if len(f.set) > 0 {
			who = f.match + " != { " + strings.Join(f.set, ", ") + " }"
		}
		g.p("\t\t%s tcp dport %s counter drop comment \"admin only\"", who, adminPorts(g.c))
	}
}
