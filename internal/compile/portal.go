package compile

import (
	"fmt"
	"strings"

	"aisense/internal/config"
)

// PortalSet holds the devices that signed in at the captive portal, by hardware
// address, each until its time is up. Devices always let through stay in it.
const PortalSet = "portal_ok"

func (g *gen) portalDevs() string {
	var d []string
	for _, i := range g.c.PortalInterfaces() {
		d = append(d, i.L3())
	}
	return quoted(d)
}

// portal keeps back what devices that have not signed in want to forward. Its
// own chain comes first, so no rule can let them out by mistake.
func (g *gen) portal() {
	devs := g.portalDevs()
	if devs == "" {
		return
	}
	always := ""
	if l := g.c.Portal.AllowMACs; len(l) > 0 {
		always = fmt.Sprintf("\n\t\telements = { %s }", strings.Join(l, ", "))
	}
	g.p("\tset %s {\n\t\ttype ether_addr\n\t\tsize 65535\n\t\tflags dynamic,timeout%s\n\t}", PortalSet, always)
	g.p("\tchain portal {\n\t\ttype filter hook forward priority filter - 9; policy accept;\n\t\tiifname { %s } ether saddr != @%s ct direction original jump portal_hold\n\t}", devs, PortalSet)
	g.p("\tchain portal_hold {")
	if to := g.c.Portal.AllowTo; len(to) > 0 {
		g.p("\t\tip daddr { %s } return", strings.Join(to, ", "))
	}
	g.p("\t\tmeta l4proto tcp reject with tcp reset\n\t\treject\n\t}")
}

// portalRedirect sends the web and name requests of held devices to the
// firewall. Only plain HTTP can be answered with the sign-in page.
func (g *gen) portalRedirect() {
	devs := g.portalDevs()
	if devs == "" {
		return
	}
	held := fmt.Sprintf("iifname { %s } ether saddr != @%s meta nfproto ipv4 fib daddr type != local", devs, PortalSet)
	web := held
	if to := g.c.Portal.AllowTo; len(to) > 0 {
		web += fmt.Sprintf(" ip daddr != { %s }", strings.Join(to, ", "))
	}
	g.p("\t\t%s tcp dport 80 redirect to :%d", web, config.PortalPort)
	g.p("\t\t%s udp dport 53 redirect", held)
	g.p("\t\t%s tcp dport 53 redirect", held)
}

func (g *gen) portalInput() {
	if devs := g.portalDevs(); devs != "" {
		g.p("\t\tiifname { %s } tcp dport { 53, %d } accept comment \"captive portal\"", devs, config.PortalPort)
		g.p("\t\tiifname { %s } udp dport 53 accept comment \"captive portal\"", devs)
	}
}
