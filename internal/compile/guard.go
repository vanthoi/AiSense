package compile

import (
	"slices"
	"strings"

	"aisense/internal/config"
)

// Sets and counters of the attack protection start with "g_". Their contents
// change by themselves, so the integrity check leaves them out.
const (
	BanScan  = "g_ban_scan"  // tried many closed ports
	BanLogin = "g_ban_login" // tried many logins
	BanHand  = "g_ban_hand"  // blocked by the admin
	BanAdmin = "g_ban_admin" // a machine inside that guessed passwords; only loses SSH
	BanFound = "g_ban_found" // an outside address a detector reported
)

// Quarantine holds the MAC addresses of devices inside that are cut off the
// Internet for a while.
const Quarantine = "g_quarantine"

// quarantine stands apart from the attack protection: what was cut off stays
// so when the protection is turned off.
func (g *gen) quarantine() {
	if g.wans() == "" {
		return
	}
	g.p("\tset %s {\n\t\ttype ether_addr\n\t\tsize 4096\n\t\tflags dynamic,timeout\n\t}", Quarantine)
	// Before the rules, and for connections that are open already, too.
	g.p("\tchain quarantine {\n\t\ttype filter hook forward priority filter - 10; policy accept;\n\t\toifname { %s } ether saddr @%s counter drop\n\t}", g.wans(), Quarantine)
}

var BanSets = []string{BanScan, BanLogin, BanHand, BanAdmin, BanFound, BanProbe}

var guardCounters = []string{"g_c_blocked", "g_c_banned", "g_c_scan", "g_c_login", "g_c_nat", "g_c_flood"}

func (g *gen) wans() string {
	var d []string
	for _, i := range g.c.Interfaces {
		if i.Type == "wan" && !i.Disabled {
			d = append(d, `"`+i.L3()+`"`)
		}
	}
	return strings.Join(d, ", ")
}

// who is one way to tell senders apart. An IPv6 attacker has at least a /64 to
// take addresses from, so the whole /64 counts as one. Our neighbours on WAN
// share a /64 with each other and with the provider's router, so they count
// one by one.
type who struct{ cond, key, daddr, set string }

const net64 = "ip6 saddr & ffff:ffff:ffff:ffff::"

func (g *gen) senders() []who {
	near := []string{"fe80::/10"}
	for _, i := range g.c.Interfaces {
		if i.Type == "wan" && !i.Disabled {
			for _, p := range g.ifacePrefixes(i) {
				if s := p.Masked().String(); p.Addr().Is6() && p.Bits() < 128 && !slices.Contains(near, s) {
					near = append(near, s)
				}
			}
		}
	}
	slices.Sort(near)
	n := "{ " + strings.Join(near, ", ") + " }"
	return []who{{"", "ip saddr", "", ""}, {"ip6 saddr " + n + " ", "ip6 saddr", " . ip6 daddr", "6"}, {"ip6 saddr != " + n + " ", net64, " . ip6 daddr", "6"}}
}

func (g *gen) guarded() bool { return !g.c.Protect.Disabled && g.wans() != "" }

// guard reacts to attacks from WAN before rules and port forwards see them.
//
// Only connections an address opens itself are dropped, never answers to our
// own: an attacker who fakes the address of a DNS server must not be able to
// make us block it.
func (g *gen) guard() {
	for _, n := range guardCounters {
		g.p("\tcounter %s {\n\t}", n)
	}
	if !g.guarded() {
		return
	}
	p := g.c.Protect.WithDefaults()
	for _, f := range [][2]string{{"", "ipv4_addr"}, {"6", "ipv6_addr"}} {
		for _, n := range BanSets {
			g.p("\tset %s%s {\n\t\ttype %s\n\t\tsize 65535\n\t\tflags dynamic,timeout\n\t\ttimeout %dm\n\t}", n, f[0], f[1], p.BanMinutes)
		}
		for _, n := range []string{"g_scan", "g_login", "g_rate"} {
			g.p("\tset %s%s {\n\t\ttype %s\n\t\tsize 65535\n\t\tflags dynamic,timeout\n\t\ttimeout 2m\n\t}", n, f[0], f[1])
		}
		g.p("\tset g_open%s {\n\t\ttype %s\n\t\tsize 65535\n\t\tflags dynamic\n\t}", f[0], f[1])
	}
	g.p("\tset g_seen {\n\t\ttype ipv4_addr . inet_proto . inet_service\n\t\tsize 65535\n\t\tflags dynamic,timeout\n\t\ttimeout 1m\n\t}")
	// With the address asked for: IPv6 scanners try one port on many machines.
	g.p("\tset g_seen6 {\n\t\ttype ipv6_addr . ipv6_addr . inet_proto . inet_service\n\t\tsize 65535\n\t\tflags dynamic,timeout\n\t\ttimeout 1m\n\t}")
	all := g.senders()
	trusted := ""
	t4, t6 := g.trusted()
	if len(t4) > 0 {
		g.p("\tset trusted {\n\t\ttype ipv4_addr\n\t\tflags interval\n\t\tauto-merge\n\t\telements = { %s }\n\t}", strings.Join(t4, ", "))
		trusted = "\t\tip saddr @trusted return\n"
	}
	if len(t6) > 0 {
		g.p("\tset trusted6 {\n\t\ttype ipv6_addr\n\t\tflags interval\n\t\tauto-merge\n\t\telements = { %s }\n\t}", strings.Join(t6, ", "))
		trusted += "\t\tip6 saddr @trusted6 return\n"
	}
	trusted = strings.TrimSuffix(trusted, "\n")
	note := ""
	if g.c.LogDefault {
		note = " limit rate 5/second burst 20 packets log prefix \"" + LogPrefix + "block:guard:\"" + logGroup
	}
	g.p("\tchain guard {\n\t\ttype filter hook prerouting priority mangle; policy accept;")
	port := g.c.SSHPort()
	if port == 0 { // off; whoever knocks is still guessing
		port = 22
	}
	// The admin page refuses them itself, with an explanation.
	g.p("\t\ttcp dport %d ct state new fib daddr type local ip saddr @%s counter name \"g_c_login\" drop", port, BanAdmin)
	for _, k := range []string{"ip6 saddr", net64} { // one machine, or a network where they take turns
		g.p("\t\ttcp dport %d ct state new fib daddr type local %s @%s6 counter name \"g_c_login\" drop", port, k, BanAdmin)
	}
	// From inside, SSH is slowed down but never blocked: many connections alone are no guessing.
	if trusted != "" {
		g.p(trusted)
	}
	for _, f := range [][2]string{{"", "ip saddr"}, {"6", "ip6 saddr"}} {
		// Not this machine itself: the service watchdog asks its own SSH server.
		g.p("\t\tiifname != { \"lo\", %s } tcp dport %d ct state new fib daddr type local add @g_login%s { %s limit rate over %d/minute burst %d packets } counter name \"g_c_login\" drop", g.wans(), port, f[0], f[1], max(20, p.Logins), max(20, p.Logins))
	}
	g.probeDrop()
	g.p("\t\tiifname != { %s } return", g.wans())
	// IPv6 does not work without these, whoever sends them.
	g.p("\t\ticmpv6 type { destination-unreachable, packet-too-big, time-exceeded, parameter-problem, nd-router-solicit, nd-router-advert, nd-neighbor-solicit, nd-neighbor-advert } return")
	for _, n := range []string{BanScan, BanLogin, BanHand, BanFound} {
		g.p("\t\tct direction original ip saddr @%s counter name \"g_c_banned\" drop", n)
		for _, k := range []string{"ip6 saddr", net64} {
			g.p("\t\tct direction original %s @%s6 counter name \"g_c_banned\" drop", k, n)
		}
	}
	for _, w := range all {
		g.p("\t\t%sct state new tcp dport %d fib daddr type local add @g_login%s { %s limit rate over %d/minute burst %d packets } add @%s%s { %s } counter name \"g_c_login\" drop", w.cond, port, w.set, w.key, p.Logins, p.Logins, BanLogin, w.set, w.key)
	}
	g.p("\t\ticmp type echo-request limit rate over 10/second burst 20 packets counter name \"g_c_flood\" drop")
	g.p("\t\ticmpv6 type echo-request limit rate over 10/second burst 20 packets counter name \"g_c_flood\" drop")
	ports := map[string][]string{}
	for _, f := range g.c.PortForwards {
		if i := g.c.Iface(f.Interface); f.Enabled && i != nil && i.Type == "wan" {
			for _, pr := range protos(f.Proto) {
				ports[pr] = append(ports[pr], f.Port)
			}
		}
	}
	for _, pr := range []string{"tcp", "udp"} {
		if len(ports[pr]) > 0 {
			g.p("\t\tct state new fib daddr type local %s dport { %s } jump g_nat", pr, strings.Join(ports[pr], ", "))
		}
	}
	g.p("\t}")
	g.p("\tchain g_nat {")
	// One address first, so that it cannot use up what is meant for everyone.
	for _, w := range all {
		g.p("\t\t%sadd @g_rate%s { %s limit rate over %d/minute burst %d packets } counter name \"g_c_nat\" goto g_drop", w.cond, w.set, w.key, p.ConnRate, p.ConnRate)
		g.p("\t\t%sadd @g_open%s { %s ct count over %d } counter name \"g_c_nat\" goto g_drop", w.cond, w.set, w.key, p.ConnMax)
	}
	g.p("\t\tlimit rate over %d/second burst %d packets counter name \"g_c_flood\" goto g_drop", p.Flood, 2*p.Flood)
	g.p("\t}")
	g.p("\tchain g_drop {")
	if note != "" {
		g.p("\t\t%s", note[1:])
	}
	g.p("\t\tdrop\n\t}")
	// Counts how many different closed ports an address tries. Late answers from
	// servers we used look similar, so only packets that open something count.
	g.p("\tchain g_look {")
	if trusted != "" {
		g.p(trusted)
	}
	g.p("\t\tfib daddr type { broadcast, multicast } return\n\t\tip6 saddr fe80::/10 return\n\t\ttcp flags & (fin | syn | rst | ack) == syn goto g_count\n\t\tudp sport >= 1024 goto g_count\n\t}")
	g.p("\tchain g_count {")
	for _, w := range all {
		seen := w.key + w.daddr + " . meta l4proto . th dport"
		g.p("\t\t%s%s @g_seen%s return", w.cond, seen, w.set)
		g.p("\t\t%sadd @g_seen%s { %s }", w.cond, w.set, seen)
		g.p("\t\t%sadd @g_scan%s { %s limit rate over %d/minute burst %d packets } add @%s%s { %s } counter name \"g_c_scan\"%s", w.cond, w.set, w.key, p.ScanPorts, p.ScanPorts, BanScan, w.set, w.key, note)
	}
	g.p("\t}")
}

func (g *gen) trusted() (v4, v6 []string) {
	return split(aliasPrefixes(config.Alias{Values: g.c.Protect.Trusted}))
}

// opened limits IPv6 connections from WAN to a machine that a rule opens to
// the Internet. It does for them what forwarded ports have for IPv4.
func (g *gen) opened(r config.Rule, m string) {
	if r.Action != "pass" || !g.c.RuleFromWAN(r) || !g.guarded() || strings.Contains(m, "nfproto ipv4") {
		return
	}
	cond := ""
	if !strings.Contains(m, "nfproto ipv6") {
		cond = "meta nfproto ipv6 "
	}
	if g.c.Group(r.Interface) != nil || r.Interface == config.Floating {
		cond += "iifname { " + g.wans() + " } "
	}
	if _, t6 := g.trusted(); len(t6) > 0 {
		cond += "ip6 saddr != @trusted6 "
	}
	g.p("\t\t%s%sct state new fib daddr type != local jump g_nat", pre(m), cond)
}

func (g *gen) lookForScans() {
	if g.guarded() {
		g.p("\t\tiifname { %s } jump g_look", g.wans())
	}
}

// StripDynamic removes the contents of the sets that fill and empty by
// themselves from a table listing: those of attack protection ("g_") and the
// way to the intrusion prevention.
func StripDynamic(s string) string {
	var out []string
	set, skip := false, false
	for _, l := range strings.Split(s, "\n") {
		t := strings.TrimSpace(l)
		switch {
		case strings.HasPrefix(t, "set "):
			set = strings.HasPrefix(t, "set g_") || strings.HasPrefix(t, "set ips_gate") || strings.HasPrefix(t, "set zd_")
		case set && strings.HasPrefix(t, "elements = {"):
			skip = true
		}
		if skip {
			skip = !strings.HasSuffix(t, "}")
			continue
		}
		if set && strings.HasPrefix(t, "size ") { // newer kernels add "# count 3"
			l, _, _ = strings.Cut(l, "#")
			l = strings.TrimRight(l, " \t")
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}
