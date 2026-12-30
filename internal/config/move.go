package config

import (
	"fmt"
	"slices"
	"strings"
)

// MoveTo fits a config from another machine to the cards of m: each role keeps
// its settings but gets m's card. What needs a card m does not have is left
// out and listed in notes.
func (c *Config) MoveTo(m *Config) (n *Config, notes []string) {
	n = c.Clone()
	n.Admin = m.Admin
	n.Interfaces, n.Cards, n.VLANs, n.Bridges = nil, slices.Clone(m.Cards), slices.Clone(m.VLANs), slices.Clone(m.Bridges)
	n.Laggs, n.Tunnels = slices.Clone(m.Laggs), slices.Clone(m.Tunnels)
	if len(c.VLANs)+len(c.Bridges)+len(c.Laggs) > 0 {
		notes = append(notes, "VLANs, bridges and LAGGs belong to the cards of the other machine and were left out. Make them again under Interface assignments.")
	}
	if n.SSH = m.SSH; c.SSH != nil {
		notes = append(notes, "The SSH settings and keys belong to the accounts of the other machine and were left out.")
	}
	n.Wireless = nil
	for _, w := range c.Wireless {
		if m.WiFi(w.MAC) != nil {
			n.Wireless = append(n.Wireless, w)
		}
	}
	gone := map[string]bool{}
	for _, i := range c.Interfaces {
		if m.Iface(i.ID) == nil {
			gone[i.ID] = true
			notes = append(notes, fmt.Sprintf("This machine has no card for %s, so its settings were left out.", i.Name))
		}
	}
	for _, here := range m.Interfaces {
		i := here
		if old := c.Iface(here.ID); old != nil {
			i = *old
			i.Device, i.MAC, i.Port, i.Type = here.Device, here.MAC, here.Port, here.Type
			if strings.EqualFold(i.CloneMAC, here.MAC) {
				i.CloneMAC = "" // the card already has it
			}
			if i.Type == "wan" && i.CloneMAC == "" && old.MAC != "" && !strings.EqualFold(old.MAC, here.MAC) {
				notes = append(notes, fmt.Sprintf("The old WAN card had MAC %s. If the provider only accepts that device, enter this MAC under Interfaces, WAN.", old.MAC))
			}
			if i.Type == "lan" && i.Address != here.Address && i.Mode == "static" {
				host, _, _ := strings.Cut(i.Address, "/")
				notes = append(notes, fmt.Sprintf("The address of %s changes to %s. After applying, open https://%s:%d and confirm there before the time runs out.", i.Name, host, host, m.Web.Port))
			}
		}
		n.Interfaces = append(n.Interfaces, i)
	}
	// What speaks of a missing card is left out, or turned off with its settings
	// kept: the rest of the backup stays usable.
	lost := func(id string) bool { return gone[id] }
	off := func(what string) {
		notes = append(notes, fmt.Sprintf("%s was turned off: this machine has no card it used. Choose one on its page and turn it on again.", what))
	}
	if p := &n.PPPoEServer; lost(p.Interface) {
		if p.Enabled {
			off("PPPoE Server")
		}
		p.Enabled, p.Interface = false, ""
	}
	if p := &n.Portal; slices.ContainsFunc(p.Interfaces, lost) {
		p.Interfaces = slices.DeleteFunc(slices.Clone(p.Interfaces), lost)
		if len(p.Interfaces) == 0 && p.Enabled {
			p.Enabled = false
			off("Captive Portal")
		}
	}
	if m := &n.SNMP; slices.ContainsFunc(m.Interfaces, lost) {
		m.Interfaces = slices.DeleteFunc(slices.Clone(m.Interfaces), lost)
		if len(m.Interfaces) == 0 && m.Enabled {
			m.Enabled = false
			off("SNMP")
		}
	}
	if u := &n.UPnP; lost(u.WAN) || slices.ContainsFunc(u.Interfaces, lost) {
		u.Interfaces = slices.DeleteFunc(slices.Clone(u.Interfaces), lost)
		if (lost(u.WAN) || len(u.Interfaces) == 0) && u.Enabled() {
			u.IGD, u.PCP = false, false
			off("UPnP")
		}
		if lost(u.WAN) {
			u.WAN = ""
		}
	}
	if m := &n.IGMP; lost(m.Upstream) || slices.ContainsFunc(m.Downstream, lost) {
		m.Downstream = slices.DeleteFunc(slices.Clone(m.Downstream), lost)
		if (lost(m.Upstream) || len(m.Downstream) == 0) && m.Enabled {
			m.Enabled = false
			off("IGMP Proxy")
		}
		if lost(m.Upstream) {
			m.Upstream = ""
		}
	}
	drop := func(what string, before, after int) {
		if before > after {
			notes = append(notes, fmt.Sprintf("%s: %d entries for a missing card were left out.", what, before-after))
		}
	}
	n.Wake = slices.DeleteFunc(slices.Clone(c.Wake), func(w WakeHost) bool { return lost(w.Interface) })
	drop("Wake-on-LAN", len(c.Wake), len(n.Wake))
	n.Shaper = slices.DeleteFunc(slices.Clone(c.Shaper), func(x Shaping) bool { return lost(x.Interface) })
	drop("Bandwidth", len(c.Shaper), len(n.Shaper))
	n.DDNS = slices.DeleteFunc(slices.Clone(c.DDNS), func(d DynDNS) bool { return lost(d.Interface) })
	drop("Dynamic DNS", len(c.DDNS), len(n.DDNS))
	n.VirtualIPs = slices.DeleteFunc(slices.Clone(c.VirtualIPs), func(v VirtualIP) bool { return lost(v.Interface) })
	drop("Virtual IP", len(c.VirtualIPs), len(n.VirtualIPs))
	n.VPN.keepReach(n)
	for _, r := range []*Relay{&n.Relay, &n.Relay6} {
		r.Interfaces = slices.DeleteFunc(r.Interfaces, func(id string) bool { return gone[id] })
		if len(r.Interfaces) == 0 {
			r.Enabled = false
		}
	}
	n.Groups = nil
	for _, g := range c.Groups {
		g.Members = slices.DeleteFunc(slices.Clone(g.Members), func(id string) bool { return gone[id] })
		if len(g.Members) == 0 {
			gone[g.ID] = true
		} else {
			n.Groups = append(n.Groups, g)
		}
	}
	uses := func(iface string, places ...string) bool {
		for _, p := range places {
			if id, _, ok := strings.Cut(p, ":"); ok && gone[id] {
				return true
			}
		}
		return gone[iface]
	}
	n.Rules, n.PortForwards = []Rule{}, []PortForward{}
	c.Advanced.TFTP = slices.DeleteFunc(slices.Clone(c.Advanced.TFTP), func(id string) bool { return gone[id] })
	for _, r := range c.Rules {
		if len(r.Ifaces) > 0 { // a floating rule keeps the cards that are left
			r.Ifaces = slices.DeleteFunc(slices.Clone(r.Ifaces), func(id string) bool { return gone[id] })
			if len(r.Ifaces) == 0 {
				continue
			}
		}
		if !uses(r.Interface, r.Src, r.Dst) {
			n.Rules = append(n.Rules, r)
		}
	}
	for _, p := range c.PortForwards {
		if !uses(p.Interface, p.Src) {
			n.PortForwards = append(n.PortForwards, p)
		}
	}
	n.NAT.OneToOne = slices.DeleteFunc(slices.Clone(c.NAT.OneToOne), func(o OneToOne) bool { return gone[o.Interface] })
	n.NAT.Rules = slices.DeleteFunc(slices.Clone(c.NAT.Rules), func(o Outbound) bool { return uses(o.Interface, o.Src, o.Dst) })
	n.ForgetWANs()
	if d := len(c.Rules) + len(c.PortForwards) - len(n.Rules) - len(n.PortForwards); d > 0 {
		notes = append(notes, fmt.Sprintf("%d rules that use a missing card were left out.", d))
	}
	return n, notes
}
