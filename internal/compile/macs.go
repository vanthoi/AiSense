package compile

import (
	"slices"
	"strings"
)

// Who may use a LAN at all. Told by hardware address, an address typed in by
// hand does not get round it; single addresses can be cut off as well. It stands before the other chains, so that what
// is already open stops as well.
func (g *gen) machines() {
	var rules []string
	for _, i := range g.c.Interfaces {
		if i.Disabled || i.Type == "wan" {
			continue
		}
		list := func(l []string) string {
			slices.Sort(l)
			return "{ " + strings.Join(slices.Compact(l), ", ") + " }"
		}
		var refused, known []string
		for _, m := range i.DHCP.Blocked {
			refused = append(refused, strings.ToLower(m))
		}
		if len(refused) > 0 {
			rules = append(rules, "iifname \""+i.L3()+"\" ether saddr "+list(refused)+" counter drop comment \"refused:"+i.ID+"\"")
		}
		if len(i.DHCP.BlockedIPs) > 0 {
			rules = append(rules, "iifname \""+i.L3()+"\" ip saddr "+list(slices.Clone(i.DHCP.BlockedIPs))+" counter drop comment \"refused:"+i.ID+"\"")
		}
		if !i.DHCP.Enforce {
			continue
		}
		for _, l := range i.DHCP.Static {
			known = append(known, strings.ToLower(l.MAC))
		}
		if len(known) > 0 {
			// Through the firewall only: the way to the admin page stays open.
			rules = append(rules, "iifname \""+i.L3()+"\" ether saddr != "+list(known)+" counter drop comment \"unknown:"+i.ID+"\"")
		}
	}
	if len(rules) == 0 {
		return
	}
	for _, hook := range []string{"input", "forward"} {
		g.p("\tchain machines_%s {\n\t\ttype filter hook %s priority filter - 10; policy accept;", hook, hook)
		for _, r := range rules {
			// What is for the firewall itself is not checked against the list.
			if hook == "input" && strings.Contains(r, "comment \"unknown:") {
				continue
			}
			g.p("\t\t%s", r)
		}
		g.p("\t}")
	}
}
