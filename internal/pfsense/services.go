package pfsense

// The services both have: Wake-on-LAN, UPnP, IGMP proxy, bandwidth, captive
// portal and PPPoE server.

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strconv"
	"strings"

	"aisense/internal/config"
)

// mapped are the interfaces here for a list of pfSense ones; what is not
// imported is left out.
func (im *importer) mapped(keys string) (out []string) {
	for _, k := range list(keys) {
		if id := im.at[k]; id != "" && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

// part puts one group of settings in place, or says why not.
func (im *importer) part(kind string, change func(c *config.Config)) bool {
	return im.add(kind, "-", change)
}

func (im *importer) wake() {
	all, done := im.f.root.all("wol/wolentry"), 0
	for _, n := range all {
		name := n.get("descr")
		if name == "" {
			name = n.get("mac")
		}
		if im.at[n.get("interface")] == "" {
			im.skip("Wake-on-LAN", name, errNotChosen)
			continue
		}
		if im.add("Wake-on-LAN", name, func(c *config.Config) {
			mac := strings.ToLower(n.get("mac"))
			c.Wake = append(slices.DeleteFunc(c.Wake, func(w config.WakeHost) bool { return strings.EqualFold(w.MAC, mac) }), config.WakeHost{Interface: im.at[n.get("interface")], MAC: mac, Name: n.get("descr")})
		}) {
			done++
		}
	}
	if len(all) > 0 {
		im.count("Wake-on-LAN", done, len(all))
	}
}

func (im *importer) upnp() {
	n := im.f.root.one("installedpackages/miniupnpd/config")
	if n == nil || n.get("enable") == "" {
		return
	}
	u := config.UPnP{IGD: n.get("enable_upnp") != "", PCP: n.get("enable_natpmp") != "", WAN: im.at[n.get("ext_iface")],
		Interfaces: im.mapped(n.get("iface_array")), DefaultDeny: n.get("permdefault") != ""}
	for i := 1; i <= 20; i++ {
		if r := n.get("permuser" + strconv.Itoa(i)); r != "" {
			u.Rules = append(u.Rules, r)
		}
	}
	if !u.IGD && !u.PCP {
		u.IGD = true
	}
	im.part("UPnP", func(c *config.Config) { c.UPnP = u })
}

func (im *importer) snmp() {
	n := im.f.root.one("snmpd")
	if n == nil || !n.has("enable") {
		return
	}
	line := func(name string) string { return strings.Join(strings.Fields(n.get(name)), " ") }
	m := config.SNMP{Enabled: true, Version: "2c", Community: n.get("rocommunity"), Location: line("syslocation"), Contact: line("syscontact")}
	for _, i := range im.c.Interfaces {
		if i.Type == "lan" && !i.Disabled {
			m.Interfaces = append(m.Interfaces, i.ID)
		}
	}
	if m.Community == "public" || m.Community == "private" || len(m.Interfaces) == 0 {
		m.Enabled, m.Community = false, ""
		im.note(true, "SNMP is imported switched off: choose a community other than public under Services, SNMP, and switch it on.")
	}
	im.part("SNMP", func(c *config.Config) { c.SNMP = m })
}

func (im *importer) igmp() {
	all := im.f.root.all("igmpproxy/igmpentry")
	if len(all) == 0 {
		return
	}
	g := config.IGMP{Enabled: true}
	for _, n := range all {
		id := im.at[n.get("ifname")]
		if id == "" {
			im.skip("IGMP proxy", n.get("ifname"), errNotChosen)
			continue
		}
		if n.get("type") != "upstream" {
			g.Downstream = append(g.Downstream, id)
			continue
		}
		g.Upstream = id
		for _, a := range list(n.get("address")) {
			if _, err := netip.ParsePrefix(a); err == nil {
				g.Sources = append(g.Sources, a)
			}
		}
	}
	im.part("IGMP proxy", func(c *config.Config) { c.IGMP = g })
}

// mbit turns a figure and its unit into Mbit/s, 0 when AiSense cannot say it.
func mbit(n, unit string) float64 {
	v, err := strconv.ParseFloat(n, 64)
	if err != nil {
		return 0
	}
	switch unit {
	case "Mb":
		return v
	case "Kb":
		return v / 1000
	case "Gb":
		return v * 1000
	case "b":
		return v / 1e6
	}
	return 0
}

// shaping takes the line speeds of the ALTQ shaper: what is sent out of WAN is
// the upload, what is sent out of a LAN the download.
func (im *importer) shaping() {
	queues := im.f.root.all("shaper/queue")
	if len(queues) == 0 {
		return
	}
	sum := map[string]*config.Shaping{}
	for _, q := range queues {
		id, v := im.at[q.get("interface")], mbit(q.get("bandwidth"), q.get("bandwidthtype"))
		i := im.c.Iface(id)
		if i == nil || v == 0 || q.get("enabled") == "" {
			continue
		}
		wan, up := id, true
		if i.Type != "wan" {
			up = false
			wan = ""
			for _, x := range im.c.Interfaces {
				if x.Type == "wan" && wan == "" {
					wan = x.ID
				}
			}
		}
		if wan == "" {
			continue
		}
		if sum[wan] == nil {
			sum[wan] = &config.Shaping{Interface: wan}
		}
		if up {
			sum[wan].Up = v
		} else {
			sum[wan].Down = max(sum[wan].Down, v)
		}
	}
	for _, s := range sum {
		im.part("bandwidth", func(c *config.Config) {
			c.Shaper = append(slices.DeleteFunc(c.Shaper, func(x config.Shaping) bool { return x.Interface == s.Interface }), *s)
		})
	}
	im.note(true, "Of the traffic shaper only the speed of each line is imported; AiSense shares it out by itself, so queues and their priorities are not.")
}

// limiters turns rules that pass through a limiter into limits of those
// addresses. In a rule the first pipe is for what comes in on the interface.
func (im *importer) limiters() {
	pipes := map[string]*node{}
	for _, q := range im.f.root.all("dnshaper/queue") {
		pipes[q.get("name")] = q
		for _, child := range q.all("queue") {
			pipes[child.get("name")] = q
		}
	}
	if len(pipes) == 0 {
		return
	}
	speed := func(name string) float64 {
		q := pipes[name]
		if q == nil {
			return 0
		}
		b := q.one("bandwidth/item")
		if b == nil {
			return 0
		}
		return mbit(b.get("bw"), b.get("bwscale"))
	}
	done, of := 0, 0
	seen := map[string]bool{}
	for _, r := range im.f.root.all("filter/rule") {
		in, out := r.get("dnpipe"), r.get("pdnpipe")
		if in == "" && out == "" || r.has("disabled") {
			continue
		}
		of++
		name := r.get("descr")
		if name == "" {
			name = in
		}
		i := im.c.Iface(im.at[r.get("interface")])
		if i == nil {
			im.skip("limit", name, errNotChosen)
			continue
		}
		up, down := speed(in), speed(out)
		if i.Type == "wan" {
			up, down = down, up
		}
		target, err := im.endpoint(r.one("source"))
		if err != nil {
			im.skip("limit", name, err)
			continue
		}
		if target == "any" {
			target = i.ID + ":net"
		}
		key := fmt.Sprint(target, up, down)
		if seen[key] {
			done++
			continue
		}
		seen[key] = true
		shared := pipes[in] != nil && pipes[in].get("mask") == "none"
		// Importing again replaces what an earlier import brought.
		im.c.Limits = slices.DeleteFunc(im.c.Limits, func(l config.Limit) bool { return l.Name == name && l.Target == target })
		id := nextID("limit", 1, func(s string) bool {
			return slices.ContainsFunc(im.c.Limits, func(l config.Limit) bool { return l.ID == s })
		})
		if im.add("limit", name, func(c *config.Config) {
			c.Limits = append(c.Limits, config.Limit{ID: id, Name: name, Target: target, Up: up, Down: down, Shared: shared})
		}) {
			done++
		}
	}
	if of > 0 {
		im.count("Limits", done, of)
	}
}

func text64(s string) string {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return ""
	}
	return string(b)
}

func (im *importer) portal() {
	root := im.f.root.one("captiveportal")
	if root == nil {
		return
	}
	taken := false
	for k := range root.Kids {
		z := &root.Kids[k]
		if !z.has("enable") {
			continue
		}
		name := z.XMLName.Local
		if taken {
			im.skip("captive portal", name, errors.New("AiSense has one captive portal; its interfaces can all be added to it"))
			continue
		}
		p := config.Portal{Enabled: true, Interfaces: im.mapped(z.get("interface")), Terms: text64(z.get("termsconditions"))}
		method := z.get("auth_method")
		p.Accept = method == "none" || method == ""
		p.Accounts = !p.Accept
		p.Vouchers = im.f.root.has("voucher/" + name + "/enable")
		if m, err := strconv.Atoi(z.get("timeout")); err == nil && m > 0 {
			p.Hours = min(720, max(1, (m+59)/60))
		}
		for _, m := range z.all("passthrumac") {
			if m.get("action") != "block" && m.get("mac") != "" {
				p.AllowMACs = append(p.AllowMACs, strings.ToLower(m.get("mac")))
			}
		}
		for _, a := range z.all("allowedip") {
			v := a.get("ip")
			if sn := a.get("sn"); sn != "" && sn != "32" {
				v += "/" + sn
			}
			if v != "" {
				p.AllowTo = append(p.AllowTo, v)
			}
		}
		if !im.part("captive portal", func(c *config.Config) { c.Portal = p }) {
			continue
		}
		taken = true
		if z.get("page/htmltext") != "" {
			im.note(true, "The sign-in page of pfSense is not imported: it uses names only pfSense knows. Make yours under Captive Portal.")
		}
		if p.Accounts {
			im.note(true, "Guests sign in with accounts: give the users the right to use the captive portal, or choose the authentication server.")
		}
		if p.Vouchers {
			im.note(true, "Vouchers already handed out do not work here: make new ones.")
		}
	}
}

func (im *importer) pppoeServer() {
	taken := false
	for _, n := range im.f.root.all("pppoes/pppoe") {
		if n.get("mode") != "server" {
			continue
		}
		name := n.get("descr")
		if name == "" {
			name = n.get("interface")
		}
		if taken {
			im.skip("PPPoE server", name, errors.New("AiSense has one PPPoE server"))
			continue
		}
		if im.at[n.get("interface")] == "" {
			im.skip("PPPoE server", name, errNotChosen)
			continue
		}
		bits := n.get("pppoe_subnet")
		if bits == "" || bits == "32" {
			bits = "24"
		}
		s := config.PPPoEServer{Enabled: true, Interface: im.at[n.get("interface")], Address: n.get("localip") + "/" + bits, Auth: []string{"mschap2", "chap"}}
		if strings.Contains(strings.ToLower(n.get("paporchap")), "pap") {
			s.Auth = append(s.Auth, "pap")
		}
		for _, d := range []string{n.get("dns1"), n.get("dns2")} {
			if d != "" {
				s.DNS = append(s.DNS, d)
			}
		}
		if m, err := strconv.Atoi(n.get("n_pppoe_units")); err == nil {
			s.Max = m
		}
		if im.add("PPPoE server", name, func(c *config.Config) { c.PPPoEServer = s }) {
			taken = true
			if accounts := strings.Fields(n.get("username")); len(accounts) > 0 {
				var names []string
				for _, a := range accounts {
					u, _, _ := strings.Cut(a, ":")
					names = append(names, u)
				}
				im.note(true, "Accounts of the PPPoE server are not imported; add them under Users with the right to dial in: {0}", strings.Join(names, ", "))
			}
		}
	}
}
