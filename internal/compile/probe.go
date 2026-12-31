package compile

// A machine inside that tries port after port of the firewall loses its way to
// the firewall for a while. It keeps DHCP, names and the Internet: a mistake
// must not take a machine off the network.

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"aisense/internal/config"
)

// BanProbe holds the addresses inside that did so.
const BanProbe = "g_ban_probe"

func (g *gen) probed() bool { return g.guarded() && !g.c.Protect.NoInside }

// insideDevs are the local networks. A management port is the administrator's
// own: scanning from there is their work.
func (g *gen) insideDevs() string {
	var d []string
	for _, i := range g.c.Interfaces {
		if i.Type == "lan" && !i.Disabled {
			d = append(d, `"`+i.L3()+`"`)
		}
	}
	return strings.Join(d, ", ")
}

// probeDrop belongs in the guard chain, before it leaves what is not from WAN.
func (g *gen) probeDrop() {
	if !g.probed() || g.insideDevs() == "" {
		return
	}
	for _, f := range [][3]string{{"ip saddr", "", "67"}, {"ip6 saddr", "6", "547"}} {
		g.p("\t\tiifname { %s } ct direction original fib daddr type local %s @%s%s meta l4proto { tcp, udp } th dport != { 53, %s } counter name \"g_c_banned\" drop", g.insideDevs(), f[0], BanProbe, f[1], f[2])
	}
}

// probeJump stands early in the input chain: rules that let LAN go anywhere
// would otherwise take the knocks before they are counted.
func (g *gen) probeJump() {
	if !g.probed() || g.insideDevs() == "" {
		return
	}
	known := []string{strconv.Itoa(g.c.Web.Port), "53", "67", "123", "547", strconv.Itoa(config.PortalPort), strconv.Itoa(config.BlockPort)}
	if p := g.c.SSHPort(); p != 0 {
		known = append(known, strconv.Itoa(p))
	}
	slices.Sort(known)
	g.p("\t\tiifname { %s } ct state new fib daddr type local meta l4proto tcp tcp dport != { %s } jump g_probe", g.insideDevs(), strings.Join(known, ", "))
	g.p("\t\tiifname { %s } ct state new fib daddr type local meta l4proto udp udp sport >= 1024 udp dport != { %s } jump g_probe", g.insideDevs(), strings.Join(known, ", "))
}

// probeChain counts the different ports an address tries, as g_look does for
// WAN, and needs its sets.
func (g *gen) probeChain() {
	if !g.probed() || g.insideDevs() == "" {
		return
	}
	p := g.c.Protect.WithDefaults()
	for _, f := range [][2]string{{"", "ipv4_addr"}, {"6", "ipv6_addr"}} {
		g.p("\tset g_probed%s {\n\t\ttype %s . inet_proto . inet_service\n\t\tsize 65535\n\t\tflags dynamic,timeout\n\t\ttimeout 1m\n\t}", f[0], f[1])
		g.p("\tset g_probes%s {\n\t\ttype %s\n\t\tsize 65535\n\t\tflags dynamic,timeout\n\t\ttimeout 2m\n\t}", f[0], f[1])
	}
	g.p("\tchain g_probe {")
	t4, t6 := split(aliasPrefixes(config.Alias{Values: append(slices.Clone(g.c.Protect.Trusted), g.c.Web.Allow...)}))
	for _, f := range []struct {
		match string
		l     []string
	}{{"ip saddr", t4}, {"ip6 saddr", t6}} {
		if len(f.l) > 0 {
			g.p("\t\t%s { %s } return", f.match, strings.Join(f.l, ", "))
		}
	}
	limit := fmt.Sprintf("limit rate over %d/minute burst %d packets", p.ScanPorts, p.ScanPorts)
	for _, f := range [][2]string{{"ip saddr", ""}, {"ip6 saddr", "6"}} {
		key, set := f[0], f[1]
		g.p("\t\t%s . meta l4proto . th dport @g_probed%s return", key, set)
		g.p("\t\tadd @g_probed%s { %s . meta l4proto . th dport }", set, key)
		g.p("\t\tadd @g_probes%s { %s %s } add @%s%s { %s timeout %dm } counter name \"g_c_scan\"", set, key, limit, BanProbe, set, key, p.AdminMinutes)
	}
	g.p("\t}")
}
