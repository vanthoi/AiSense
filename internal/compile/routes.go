package compile

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"aisense/internal/config"
)

// With several WANs a packet mark says which way a connection takes. The
// routing tables and the "ip rule" entries that turn a mark into a way are
// kept by package gateway.
const (
	MarkMask   = 0x7f0000 // number of the WAN or gateway group
	MarkStrict = 0x800000 // this way or none
	markAll    = MarkMask | MarkStrict
	markKeep   = 0xffffffff &^ markAll
)

// WayNumber is the number of a WAN (1 to 9) or gateway group (from 33), or 0.
// It is the mark, and 100 more is the routing table.
func WayNumber(id string) int {
	if n := config.WANNumber(id); n > 0 {
		return n
	}
	if n, err := strconv.Atoi(strings.TrimPrefix(id, "gw")); err == nil && strings.HasPrefix(id, "gw") {
		return 32 + n
	}
	return 0
}

func Mark(id string) uint32 { return uint32(WayNumber(id)) << 16 }

// routes keeps each connection on the WAN it began on, and sends new ones
// where the rules say.
func (g *gen) routes() {
	if !g.c.MultiWAN() {
		return
	}
	pin := func(m uint32) string {
		return fmt.Sprintf("ct mark set ct mark & 0x%08x | 0x%08x", uint32(markKeep), m)
	}
	free := fmt.Sprintf("ct mark & 0x%08x == 0x00000000", uint32(MarkMask))
	wans := g.c.WANs()
	g.p("\tchain way_in {\n\t\ttype filter hook prerouting priority mangle + 1; policy accept;")
	for _, w := range wans {
		g.p("\t\tiifname %q ct direction original %s %s", w.L3(), free, pin(Mark(w.ID)))
	}
	g.p("\t\tiifname { %s } accept", quoteL3(wans))
	g.p("\t\tct mark & 0x%08x != 0x00000000 meta mark set ct mark & 0x%08x accept", uint32(MarkMask), uint32(markAll))
	pick := g.pickChains()
	for _, x := range g.c.Groups { // in the order in which the rules are checked
		if pick["pick_"+x.ID] != nil {
			var l []config.Interface
			for _, m := range x.Members {
				l = append(l, *g.c.Iface(m))
			}
			g.p("\t\tiifname { %s } ct state new jump pick_%s", quoteL3(l), x.ID)
		}
	}
	for _, i := range g.c.Interfaces {
		if pick["pick_"+i.ID] != nil {
			g.p("\t\tiifname %q ct state new jump pick_%s", i.L3(), i.ID)
		}
	}
	g.p("\t}")
	for _, n := range sortedKeys(pick) {
		g.p("\tchain %s {", n)
		for _, l := range pick[n] {
			g.p("\t\t%s", l)
		}
		g.p("\t}")
	}
	// What this machine answers goes back the way the question came.
	g.p("\tchain way_self {\n\t\ttype route hook output priority mangle; policy accept;\n\t\tct direction reply ct mark & 0x%08x != 0x00000000 meta mark set ct mark & 0x%08x\n\t}", uint32(MarkMask), uint32(markAll))
	g.p("\tchain way_out {\n\t\ttype filter hook postrouting priority mangle; policy accept;")
	for _, w := range wans {
		g.p("\t\toifname %q %s meta mark & 0x%08x != 0x00000000 %s", w.L3(), free, uint32(MarkStrict), pin(Mark(w.ID)|MarkStrict))
		g.p("\t\toifname %q %s %s", w.L3(), free, pin(Mark(w.ID)))
	}
	g.p("\t}")
}

// pickChains repeats the rules of the interfaces where one chooses a gateway.
// Any rule that matches ends the search, as it does in the filter.
func (g *gen) pickChains() map[string][]string {
	uses := func(id string) bool {
		return slices.ContainsFunc(g.c.Rules, func(r config.Rule) bool { return r.Enabled && r.Interface == id && r.Gateway != "" })
	}
	out := map[string][]string{}
	add := func(id string, all bool) {
		n := "pick_" + id
		last := 0
		for _, r := range g.c.Rules {
			if !r.Enabled || r.Interface != id {
				continue
			}
			set := ""
			if r.Gateway != "" {
				m := Mark(r.Gateway)
				if r.GatewayStrict {
					m |= MarkStrict
				}
				set = fmt.Sprintf("meta mark set 0x%08x ", m)
			}
			for _, m := range g.ruleMatches(r) {
				out[n] = append(out[n], pre(m)+set+"accept")
			}
			if set != "" {
				last = len(out[n])
			}
		}
		if !all { // nothing after the last one matters
			out[n] = out[n][:last]
		}
		if len(out[n]) == 0 {
			delete(out, n)
		}
	}
	for _, i := range g.c.Interfaces {
		if i.Type != "wan" && uses(i.ID) {
			add(i.ID, false)
		}
	}
	for _, x := range g.c.Groups {
		if uses(x.ID) || slices.ContainsFunc(x.Members, uses) {
			add(x.ID, true)
		}
	}
	return out
}

func sortedKeys(m map[string][]string) []string {
	var l []string
	for k := range m {
		l = append(l, k)
	}
	slices.Sort(l)
	return l
}

func quoteL3(l []config.Interface) string {
	var d []string
	for _, i := range l {
		d = append(d, fmt.Sprintf("%q", i.L3()))
	}
	return strings.Join(d, ", ")
}

// foreignPrefixes hides a LAN behind the address of a WAN that did not give it
// its IPv6 addresses: no answer would find its way back to them there.
func (g *gen) foreignPrefixes(w config.Interface) {
	if !g.c.MultiWAN() || w.IPv6.Mode == "" {
		return
	}
	var l []config.Interface
	for _, i := range g.c.Interfaces {
		if i.Type == "lan" && i.IPv6.Mode != "" && g.c.Uplink(i).ID != w.ID {
			l = append(l, i)
		}
	}
	if len(l) > 0 {
		g.p("\t\tiifname { %s } oifname %q meta nfproto ipv6 masquerade", quoteL3(l), w.L3())
	}
}

// VLANDropIn gives everything sent into a VLAN its priority. The kernel sorts
// packets into classes by their own marking first; all of them get the same.
func VLANDropIn(v config.VLAN) string {
	if v.Priority == 0 {
		return ""
	}
	return "# Generated by AiSense. Do not edit.\n[VLAN]\nEgressQOSMaps=" + strings.Join(VLANMap(v, "-"), " ") + "\n"
}

// VLANMap lists the class each kind of packet gets.
func VLANMap(v config.VLAN, sep string) []string {
	var l []string
	for k := range 8 {
		l = append(l, fmt.Sprintf("%d%s%d", k, sep, v.Priority))
	}
	return l
}
