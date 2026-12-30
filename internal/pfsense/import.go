package pfsense

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"aisense/internal/config"
)

// Note says something about the import. Text has {0}, {1} for Args, so that the
// page can show it in its language.
type Note struct {
	Warn bool     `json:"warn,omitempty"` // needs attention, not only information
	Text string   `json:"text"`
	Args []string `json:"args,omitempty"`
}

// Count is how much of one kind was taken over.
type Count struct {
	What string `json:"what"`
	Done int    `json:"done"`
	Of   int    `json:"of"`
}

type Report struct {
	Counts []Count `json:"counts"`
	Notes  []Note  `json:"notes"`
}

// Choice is one place an interface of pfSense can go.
type Choice struct {
	Value string   `json:"value"`
	Text  string   `json:"text"`
	Args  []string `json:"args,omitempty"`
}

// Port is an interface in the pfSense file.
type Port struct {
	Key     string   `json:"key"` // wan, lan, opt1
	Name    string   `json:"name"`
	Device  string   `json:"device"`
	Address string   `json:"address"`
	Choices []Choice `json:"choices"`
	Suggest string   `json:"suggest"`
}

type File struct{ root *node }

func Read(b []byte) (*File, error) {
	root, err := read(b)
	if err != nil {
		return nil, err
	}
	if len(root.all("interfaces")) == 0 {
		return nil, errors.New("this is not a pfSense configuration backup (config.xml)")
	}
	return &File{root}, nil
}

func (f *File) interfaces() []*node {
	var out []*node
	if i := f.root.one("interfaces"); i != nil {
		for k := range i.Kids {
			out = append(out, &i.Kids[k])
		}
	}
	return out
}

// wire is what an interface runs over: the card of a PPPoE link, and the
// parent and number of a VLAN.
func (f *File) wire(n *node) (card string, tag int) {
	dev := n.get("if")
	for _, p := range f.root.all("ppps/ppp") {
		if p.get("if") == dev {
			dev, _, _ = strings.Cut(p.get("ports"), ",")
		}
	}
	for _, v := range f.root.all("vlans/vlan") {
		name := v.get("vlanif")
		if name == "" {
			name = v.get("if") + "." + v.get("tag")
		}
		if name == dev {
			tag, _ = strconv.Atoi(v.get("tag"))
			return v.get("if"), tag
		}
	}
	return dev, 0
}

func label(n *node) string {
	if d := n.get("descr"); d != "" {
		return d
	}
	return strings.ToUpper(n.XMLName.Local)
}

// empty is true for an assigned port pfSense does nothing with.
func (f *File) empty(n *node) bool {
	key := n.XMLName.Local
	if key == "wan" || key == "lan" || n.get("ipaddr") != "" || n.get("ipaddrv6") != "" || f.built(n) || f.member(key) {
		return false
	}
	return !n.has("enable") || slices.ContainsFunc(f.root.all("vlans/vlan"), func(v *node) bool { return v.get("if") == n.get("if") })
}

// Ports lists the interfaces of the file and where each could go in c.
func (f *File) Ports(c *config.Config) []Port {
	// Which card of c each card of pfSense is likely to be.
	likely := map[string]string{}
	for _, n := range f.interfaces() {
		key := n.XMLName.Local
		if card, tag := f.wire(n); tag == 0 && (key == "wan" || key == "lan") {
			likely[card] = key
		}
	}
	// The other cards of pfSense are offered the unused cards in the same order
	// (both number them as they sit in the machine), so that no network and its
	// rules are lost by not choosing.
	// Ports of a LAGG or bridge that are no interface need a card as well.
	devs, of := f.loose()
	others := slices.Clone(devs)
	for _, n := range f.interfaces() {
		if card, _ := f.wire(n); likely[card] == "" && !f.isTunnel(n.get("if")) && !f.built(n) && !slices.Contains(others, card) {
			others = append(others, card)
		}
	}
	slices.Sort(others)
	spare := map[string]string{} // card of pfSense -> hardware address
	for k, card := range others {
		if k < len(c.Cards) {
			spare[card] = c.Cards[k].MAC
		}
	}
	var out []Port
	for _, n := range f.interfaces() {
		key := n.XMLName.Local
		if vpnDevice(n.get("if")) {
			continue // it comes with its VPN
		}
		card, tag := f.wire(n)
		p := Port{Key: key, Name: label(n), Device: n.get("if"), Address: n.get("ipaddr"), Choices: []Choice{{Value: "", Text: "Do not import"}}}
		if s := n.get("subnet"); s != "" && p.Address != "" {
			p.Address += "/" + s
		}
		for _, i := range c.Interfaces {
			if i.Type == "mgmt" { // the way in; an import never touches it
				continue
			}
			p.Choices = append(p.Choices, Choice{Value: "if:" + i.ID, Text: "{0} ({1})", Args: []string{i.Name, i.Device}})
			if tag != 0 && i.MAC != "" {
				p.Choices = append(p.Choices, Choice{Value: "vlan:" + i.ID, Text: "VLAN {0} on the card of {1}", Args: []string{fmt.Sprint(tag), i.Name}})
			}
		}
		for _, k := range c.Cards {
			if tag != 0 {
				p.Choices = append(p.Choices, Choice{Value: "vlancard:" + k.MAC, Text: "VLAN {0} on unused card {1}", Args: []string{fmt.Sprint(tag), k.Device}})
			} else {
				p.Choices = append(p.Choices, Choice{Value: "card:" + k.MAC, Text: "Unused card {0}", Args: []string{k.Device}})
			}
		}
		// On a bridge, a LAGG or a tunnel, which is made first: no card.
		made := f.built(n) || f.isTunnel(n.get("if"))
		if made {
			p.Choices = p.Choices[:1]
			for _, i := range c.Interfaces {
				if i.Type != "mgmt" {
					p.Choices = append(p.Choices, Choice{Value: "if:" + i.ID, Text: "{0} ({1})", Args: []string{i.Name, i.Device}})
				}
			}
			p.Choices = append(p.Choices, Choice{Value: "new", Text: "New interface on {0}", Args: []string{n.get("if")}})
		} else if f.member(key) {
			p.Choices = p.Choices[:1]
			for _, k := range physical(c) {
				value, text := "card:", "Port of the bridge, on card {0}"
				if tag != 0 {
					value = "vlancard:"
				}
				p.Choices = append(p.Choices, Choice{Value: value + k.MAC, Text: text, Args: []string{k.Device}})
			}
		}
		// One of the same name is the one an earlier import made.
		was := ""
		for _, i := range c.Interfaces {
			if i.Type != "mgmt" && i.Name == label(n) && i.ID != "wan" && i.ID != "lan" {
				was = i.ID
			}
		}
		switch {
		case was != "" && key != "wan" && key != "lan" && !f.member(key):
			p.Suggest = "if:" + was
		case made:
			if (key == "wan" || key == "lan") && c.Iface(key) != nil {
				p.Suggest = "if:" + key
			} else {
				p.Suggest = "new"
			}
		case f.member(key):
			mac := spare[card]
			if i := c.Iface(key); i != nil && i.MAC != "" {
				mac = i.MAC
			}
			if mac != "" {
				p.Suggest = "card:" + mac
				if tag != 0 {
					p.Suggest = "vlancard:" + mac
				}
			}
		case (key == "wan" || key == "lan") && c.Iface(key) != nil:
			p.Suggest = "if:" + key
		case tag != 0 && likely[card] != "" && c.Iface(likely[card]) != nil && c.Iface(likely[card]).MAC != "":
			p.Suggest = "vlan:" + likely[card]
		case f.empty(n):
		case spare[card] != "" && tag != 0:
			p.Suggest = "vlancard:" + spare[card]
		case spare[card] != "":
			p.Suggest = "card:" + spare[card]
		}
		out = append(out, p)
	}
	for _, dev := range devs {
		p := Port{Key: "dev:" + dev, Name: of[dev], Device: dev, Choices: []Choice{{Value: "", Text: "Do not import"}}}
		if spare[dev] != "" {
			p.Suggest = "card:" + spare[dev]
		}
		for _, k := range physical(c) {
			p.Choices = append(p.Choices, Choice{Value: "card:" + k.MAC, Text: "Port of {0}, on card {1}", Args: []string{of[dev], k.Device}})
		}
		out = append(out, p)
	}
	return out
}

type importer struct {
	f     *File
	c     *config.Config
	r     Report
	at    map[string]string // pfSense interface -> AiSense interface ID
	gws   map[string]string // pfSense gateway or group -> WAN or group ID
	sched map[string]string // schedule name -> ID
}

func (im *importer) note(warn bool, text string, args ...string) {
	im.r.Notes = append(im.r.Notes, Note{warn, text, args})
}

// try makes one change, and keeps it only if the configuration is still valid.
func (im *importer) try(change func(c *config.Config)) error {
	n := im.c.Clone()
	change(n)
	n.Normalize()
	if err := n.Validate(); err != nil {
		return err
	}
	im.c = n
	return nil
}

func (im *importer) count(what string, done, of int) {
	if of > 0 {
		im.r.Counts = append(im.r.Counts, Count{what, done, of})
	}
}

// add is try for one item of a list; a refusal is noted with its reason.
func (im *importer) add(kind, name string, change func(c *config.Config)) bool {
	if err := im.try(change); err != nil {
		im.skip(kind, name, err)
		return false
	}
	return true
}

func (im *importer) skip(kind, name string, why error) {
	im.note(true, "Not imported, "+kind+" \"{0}\": {1}", name, why.Error())
}

// Import returns base with what the file holds and AiSense has too. choose
// says where each pfSense interface goes, as offered by Ports. Rules and NAT of
// those interfaces are replaced. base is not changed.
func (f *File) Import(base *config.Config, choose map[string]string) (*config.Config, Report, error) {
	if err := base.Validate(); err != nil {
		return nil, Report{}, fmt.Errorf("correct the current draft first: %w", err)
	}
	im := &importer{f: f, c: base.Clone(), r: Report{Counts: []Count{}, Notes: []Note{}}, at: map[string]string{}, gws: map[string]string{}, sched: map[string]string{}}
	im.clear(choose)
	made := im.links(choose)
	im.interfaces(choose, made)
	if len(im.at) == 0 {
		return nil, im.r, errors.New("choose where at least one interface goes")
	}
	im.greGif(choose)
	im.aliases()
	im.routing()
	im.schedules()
	im.virtualIPs()
	im.rules()
	im.forwards()
	im.outbound()
	im.oneToOne()
	im.dns()
	im.ddns()
	im.wake()
	im.upnp()
	im.igmp()
	im.snmp()
	im.shaping()
	im.limiters()
	im.portal()
	im.pppoeServer()
	im.ipsec()
	im.openvpnServers()
	im.openvpnClients()
	im.wireguard()
	im.system()
	im.leftOut()
	return im.c, im.r, nil
}

// clear takes away the rules and NAT that the file is about to replace, so
// that they do not stand in the way of new addresses.
func (im *importer) clear(choose map[string]string) {
	gone := map[string]bool{}
	for _, v := range choose {
		if id, ok := strings.CutPrefix(v, "if:"); ok {
			gone[id] = true
		}
	}
	rules := len(im.c.Rules) + len(im.c.PortForwards) + len(im.c.NAT.OneToOne) + len(im.c.NAT.Rules)
	im.c.Rules = slices.DeleteFunc(im.c.Rules, func(r config.Rule) bool { return gone[r.Interface] })
	im.c.PortForwards = slices.DeleteFunc(im.c.PortForwards, func(p config.PortForward) bool { return gone[p.Interface] })
	im.c.NAT.OneToOne = slices.DeleteFunc(im.c.NAT.OneToOne, func(o config.OneToOne) bool { return gone[o.Interface] })
	im.c.NAT.Rules = slices.DeleteFunc(im.c.NAT.Rules, func(o config.Outbound) bool { return gone[o.Interface] })
	if n := rules - len(im.c.Rules) - len(im.c.PortForwards) - len(im.c.NAT.OneToOne) - len(im.c.NAT.Rules); n > 0 {
		im.note(false, "{0} rules and NAT entries of the chosen interfaces are replaced by those of pfSense.", fmt.Sprint(n))
	}
}

func nextID(prefix string, from int, taken func(string) bool) string {
	for i := from; ; i++ {
		if id := fmt.Sprint(prefix, i); !taken(id) {
			return id
		}
	}
}

func (im *importer) interfaces(choose, made map[string]string) {
	done, of := 0, 0
	used := map[string]bool{}
	for _, n := range im.f.interfaces() {
		key := n.XMLName.Local
		kind, to, _ := strings.Cut(choose[key], ":")
		// A port of a bridge is no interface of its own, and one on a tunnel
		// comes with its tunnel.
		if im.f.member(key) || im.f.isTunnel(n.get("if")) {
			continue
		}
		// A card that only carries VLANs, or a port that is off, has nothing
		// to bring over when pfSense gave it no address.
		if im.f.empty(n) {
			if kind != "" {
				im.note(false, "Interface \"{0}\" has no address in pfSense: nothing to import.", label(n))
			}
			continue
		}
		if kind == "" {
			im.note(false, "Interface \"{0}\" is not imported, nor are its rules.", label(n))
			continue
		}
		of++
		// Two VLANs of one card are two places.
		place := choose[key]
		if strings.HasPrefix(kind, "vlan") {
			_, tag := im.f.wire(n)
			place += "." + strconv.Itoa(tag)
		}
		if used[place] && kind != "new" {
			im.skip("interface", label(n), errors.New("two interfaces cannot go to the same place"))
			continue
		}
		used[place] = true
		link := n.get("if")
		// A PPPoE link sits on the port it dials through.
		for _, p := range im.f.root.all("ppps/ppp") {
			if p.get("if") == link {
				link, _, _ = strings.Cut(p.get("ports"), ",")
				break
			}
		}
		port := made[link]
		if im.f.built(n) && port == "" {
			im.skip("interface", label(n), errors.New("its bridge or LAGG could not be imported"))
			continue
		}
		if kind == "if" {
			i := im.c.Iface(to)
			if i == nil || i.Type == "mgmt" {
				im.skip("interface", label(n), errors.New("that interface does not exist"))
				continue
			}
			if port != "" && i.Port != port && !im.add("interface", label(n), func(c *config.Config) {
				x := c.Iface(to)
				x.MAC, x.Port = "", port
			}) {
				continue
			}
			i = im.c.Iface(to)
			im.at[key] = to
			old, wan := i.Address, i.Type == "wan"
			if im.settings(n, to, wan, nil) {
				done++
				if now := im.c.Iface(to).Address; old != "" && now != "" && old != now {
					im.note(true, "The address of {0} changes from {1} to {2}. After applying, open this page at the new address.", im.c.Iface(to).Name, old, now)
				}
			}
			continue
		}
		_, tag := im.f.wire(n)
		card := to
		if kind == "vlan" {
			i := im.c.Iface(to)
			if i == nil || i.MAC == "" {
				im.skip("interface", label(n), errors.New("that interface does not exist"))
				continue
			}
			card = i.MAC
		}
		wan := im.f.gateway(key) != "" || n.get("ipaddr") == "pppoe"
		prefix, typ, from := "opt", "lan", 1 // the engine takes new ones under these names only
		if wan {
			prefix, typ, from = "wan", "wan", 2
		}
		id := nextID(prefix, from, func(s string) bool { return im.c.Iface(s) != nil })
		if im.settings(n, id, wan, func(c *config.Config) {
			i := config.Interface{ID: id, Name: label(n), Device: id, Type: typ, DHCP: config.DHCP{}}
			if port != "" {
				i.Port = port
			} else if strings.HasPrefix(kind, "vlan") {
				k := slices.IndexFunc(c.VLANs, func(v config.VLAN) bool { return strings.EqualFold(v.Card, card) && v.Tag == tag })
				if k < 0 {
					c.VLANs = append(c.VLANs, config.VLAN{ID: nextID("vlan", 1, func(s string) bool { return c.VLAN(s) != nil }), Card: card, Tag: tag})
					k = len(c.VLANs) - 1
				}
				i.Port = c.VLANs[k].ID
			} else {
				i.MAC = card
				c.Cards = slices.DeleteFunc(c.Cards, func(k config.Card) bool { return strings.EqualFold(k.MAC, card) })
			}
			c.Interfaces = append(c.Interfaces, i)
		}) {
			im.at[key] = id
			done++
		}
	}
	im.count("Interfaces", done, of)
}

// gateway is the fixed IPv4 gateway pfSense has for an interface.
func (f *File) gateway(key string) string {
	// An interface is a way to the Internet in pfSense when a gateway is set
	// on it. A router behind a LAN has a gateway entry too, but none there.
	own := f.root.one("interfaces").one(key).get("gateway")
	if own == "" && key != "wan" {
		return ""
	}
	def, first := f.root.get("gateways/defaultgw4"), ""
	for _, g := range f.root.all("gateways/gateway_item") {
		a, err := netip.ParseAddr(g.get("gateway"))
		if g.get("interface") != key || err != nil || !a.Is4() {
			continue
		}
		if g.get("name") == own {
			return a.String()
		}
		if g.get("name") == def || first == "" {
			first = a.String()
		}
	}
	return first
}

// settings puts address, DHCP server and the like of one interface in place.
// create adds the interface first, for one that is new.
func (im *importer) settings(n *node, id string, wan bool, create func(*config.Config)) bool {
	key, name := n.XMLName.Local, label(n)
	var cannot error
	change := func(v6 bool) func(*config.Config) {
		return func(c *config.Config) {
			if create != nil {
				create(c)
			}
			i := c.Iface(id)
			switch a := n.get("ipaddr"); a {
			case "dhcp":
				i.Mode, i.Address, i.Gateway = "dhcp", "", ""
			case "pppoe":
				i.Mode, i.Address, i.Gateway = "pppoe", "", ""
				for _, p := range im.f.root.all("ppps/ppp") {
					if p.get("if") == n.get("if") {
						secret, err := base64.StdEncoding.DecodeString(p.get("password"))
						if err != nil {
							cannot = errors.New("the PPPoE password could not be read")
						}
						i.PPPoE.User, i.PPPoE.Password, i.PPPoE.Service = p.get("username"), string(secret), p.get("provider")
					}
				}
			case "":
				if create != nil { // no address in pfSense: left alone
					i.Mode = "external"
				}
			default:
				if _, err := netip.ParseAddr(a); err != nil {
					cannot = fmt.Errorf("AiSense has no connection type %q", a)
					return
				}
				i.Mode, i.Address, i.Gateway = "static", a+"/"+n.get("subnet"), ""
				if wan {
					i.Gateway = im.f.gateway(key)
				}
			}
			if key != "wan" && key != "lan" {
				i.Disabled = !n.has("enable")
			}
			if d := n.get("descr"); d != "" {
				i.Name = d
			}
			i.BlockPrivate, i.BlockBogons = n.has("blockpriv"), n.has("blockbogons")
			if m := n.get("spoofmac"); m != "" {
				i.CloneMAC = strings.ToLower(m)
			}
			if m, err := strconv.Atoi(n.get("mtu")); err == nil {
				if i.Mode == "pppoe" {
					i.PPPoE.MTU = m
				} else {
					i.MTU = m
				}
			}
			if m, err := strconv.Atoi(n.get("mss")); err == nil && m > 40 {
				i.MSS = m - 40 // pfSense counts the headers in
			}
			if !wan {
				i.DHCP = im.dhcp(key)
			}
			if v6 {
				im.ipv6(n, i, wan)
			}
		}
	}
	err := im.try(change(true))
	if err != nil && cannot == nil && n.get("ipaddrv6") != "" {
		if im.try(change(false)) == nil {
			im.note(true, "The IPv6 settings of \"{0}\" were not imported: {1}", name, err.Error())
			return true
		}
	}
	if cannot != nil { // what was tried without it does not count
		err = cannot
	}
	if err != nil {
		im.skip("interface", name, err)
		return false
	}
	return true
}

func (im *importer) ipv6(n *node, i *config.Interface, wan bool) {
	switch a := n.get("ipaddrv6"); a {
	case "":
	case "dhcp6":
		i.IPv6.Mode = "dhcp"
	case "slaac":
		i.IPv6.Mode = "slaac"
	case "track6":
		i.IPv6.Mode, i.IPv6.From = "track", im.at[n.get("track6-interface")]
		if i.IPv6.From == "wan" {
			i.IPv6.From = ""
		}
		i.IPv6.Subnet = n.get("track6-prefix-id")
		if i.IPv6.Subnet == "0" {
			i.IPv6.Subnet = ""
		}
	default:
		if _, err := netip.ParseAddr(a); err == nil {
			i.IPv6.Mode, i.IPv6.Address = "static", a+"/"+n.get("subnetv6")
			return
		}
		im.note(true, "The IPv6 settings of \"{0}\" were not imported: {1}", label(n), "AiSense has no IPv6 type \""+a+"\"")
	}
}

func lease(seconds string) string {
	s, err := strconv.Atoi(seconds)
	switch {
	case err != nil || s < 60:
		return "2h" // the pfSense default
	case s%3600 == 0:
		return fmt.Sprint(s/3600, "h")
	}
	return fmt.Sprint(s/60, "m")
}

func (im *importer) dhcp(key string) config.DHCP {
	out := config.DHCP{Static: []config.StaticLease{}}
	d := im.f.root.one("dhcpd/" + key)
	if d == nil || !d.has("enable") {
		return out
	}
	out.Enabled, out.Start, out.End, out.Lease = true, d.get("range/from"), d.get("range/to"), lease(d.get("defaultleasetime"))
	for _, s := range d.all("staticmap") {
		if s.get("ipaddr") == "" || s.get("mac") == "" {
			im.note(false, "A DHCP reservation without a fixed address is left out: {0}", s.get("mac")+" "+s.get("hostname"))
			continue
		}
		out.Static = append(out.Static, config.StaticLease{MAC: strings.ToLower(s.get("mac")), IP: s.get("ipaddr"), Name: s.get("hostname")})
	}
	// The first IPv4 address of an element that may be there several times.
	addrs := func(name string) (l []string) {
		for _, n := range d.all(name) {
			if a, err := netip.ParseAddr(strings.TrimSpace(n.Text)); err == nil && a.Is4() && len(l) < 4 {
				l = append(l, a.String())
			}
		}
		return l
	}
	first := func(name string) string {
		if l := addrs(name); len(l) > 0 {
			return l[0]
		}
		return ""
	}
	out.Gateway, out.DNS = first("gateway"), addrs("dnsserver")
	if x := d.get("domain"); x != "" {
		out.Domain = x
	}
	out.KnownOnly = d.has("denyunknown") && d.get("denyunknown") != "disabled"
	out.Enforce = d.has("staticarp") && len(out.Static) > 0
	for _, m := range list(d.get("mac_deny")) {
		if _, err := net.ParseMAC(m); err != nil {
			im.note(true, "DHCP of \"{0}\" refuses machines by \"{1}\", which is not one whole MAC address: not taken over.", strings.ToUpper(key), m)
			continue
		}
		out.Blocked = append(out.Blocked, strings.ToLower(m))
	}
	// Its own address as time server is what "Answer NTP" does here.
	ntp := first("ntpserver")
	if i := im.f.iface(key); ntp != "" && i != nil && ntp == i.get("ipaddr") {
		im.c.Time.Serve, ntp = true, ""
	}
	if ntp != "" || d.get("nextserver") != "" || d.get("tftp") != "" || d.get("mac_allow") != "" {
		im.note(true, "DHCP of \"{0}\" has settings AiSense does not have (another time server, network boot, or a list of allowed machines). Set them up another way if you need them.", strings.ToUpper(key))
	}
	if d.has("pool") {
		im.note(true, "DHCP of \"{0}\" has a second range in pfSense. AiSense does not take it over.", strings.ToUpper(key))
	}
	return out
}

func (im *importer) aliases() {
	all := map[string]*node{}
	list := im.f.root.all("aliases/alias")
	for _, a := range list {
		all[a.get("name")] = a
	}
	// values lists an alias, with the aliases inside it written out.
	var values func(a *node, depth int) []string
	values = func(a *node, depth int) (out []string) {
		for _, v := range strings.Fields(a.get("address")) {
			if inner := all[v]; inner != nil && depth < 5 {
				out = append(out, values(inner, depth+1)...)
				continue
			}
			if a.get("type") == "port" {
				v = strings.ReplaceAll(v, ":", "-")
			}
			out = append(out, v)
		}
		return out
	}
	done := 0
	for _, a := range list {
		typ := map[string]string{"host": "address", "network": "address", "port": "port"}[a.get("type")]
		if typ == "" {
			im.skip("alias", a.get("name"), errors.New("an alias that downloads its list: add the list under Block lists"))
			continue
		}
		n := config.Alias{Name: a.get("name"), Type: typ, Values: values(a, 0), Description: a.get("descr")}
		if im.add("alias", n.Name, func(c *config.Config) {
			c.Aliases = slices.DeleteFunc(c.Aliases, func(o config.Alias) bool { return o.Name == n.Name })
			c.Aliases = append(c.Aliases, n)
		}) {
			done++
		}
	}
	im.count("Aliases", done, len(list))
}

// routing takes over gateway groups, the default gateway, monitor addresses
// and static routes.
func (im *importer) routing() {
	items := map[string]*node{}
	// The gateways pfSense makes by itself for a line that is told one have no
	// entry: they are named after the interface.
	for _, n := range im.f.interfaces() {
		id := im.at[n.XMLName.Local]
		if i := im.c.Iface(id); i == nil || i.Type != "wan" {
			continue
		}
		for _, of := range []string{label(n), n.XMLName.Local} {
			for _, how := range []string{"_DHCP", "_PPPOE"} {
				im.gws[strings.ToUpper(of)+how] = id
			}
		}
	}
	for _, g := range im.f.root.all("gateways/gateway_item") {
		items[g.get("name")] = g
		id := im.at[g.get("interface")]
		if i := im.c.Iface(id); i == nil || i.Type != "wan" || g.get("ipprotocol") == "inet6" {
			continue
		}
		im.gws[g.get("name")] = id
		if m := g.get("monitor"); m != "" {
			im.add("gateway monitor", m, func(c *config.Config) { c.Iface(id).Health.Monitor = []string{m} })
		}
	}
	groups, done := im.f.root.all("gateways/gateway_group"), 0
	for _, g := range groups {
		name := g.get("name")
		var members []config.GroupMember
		for _, it := range g.all("item") {
			p := strings.Split(strings.TrimSpace(it.Text), "|")
			if len(p) > 1 && im.gws[p[0]] != "" { // only IPv4 ones are in gws
				tier, _ := strconv.Atoi(p[1])
				members = append(members, config.GroupMember{WAN: im.gws[p[0]], Tier: tier})
			}
		}
		if len(members) == 0 {
			im.skip("gateway group", name, errors.New("none of its gateways is an imported WAN"))
			continue
		}
		var id string
		if i := slices.IndexFunc(im.c.Routing.Groups, func(o config.GatewayGroup) bool { return strings.EqualFold(o.Name, name) }); i >= 0 {
			id = im.c.Routing.Groups[i].ID
		} else {
			id = nextID("gw", 1, func(s string) bool {
				return slices.ContainsFunc(im.c.Routing.Groups, func(o config.GatewayGroup) bool { return o.ID == s })
			})
		}
		if im.add("gateway group", name, func(c *config.Config) {
			c.Routing.Groups = slices.DeleteFunc(c.Routing.Groups, func(o config.GatewayGroup) bool { return o.ID == id })
			c.Routing.Groups = append(c.Routing.Groups, config.GatewayGroup{ID: id, Name: name, Members: members, Description: g.get("descr")})
		}) {
			im.gws[name] = id
			done++
		}
	}
	im.count("Gateway groups", done, len(groups))
	if to := im.gws[im.f.root.get("gateways/defaultgw4")]; to != "" && to != "wan" {
		im.add("default gateway", im.f.root.get("gateways/defaultgw4"), func(c *config.Config) { c.Routing.Default = to })
	}
	routes, done := im.f.root.all("staticroutes/route"), 0
	for _, r := range routes {
		s := config.StaticRoute{ID: config.NewID(), Disabled: r.has("disabled"), Network: r.get("network"), Description: r.get("descr")}
		if g := items[r.get("gateway")]; g != nil {
			if a, err := netip.ParseAddr(g.get("gateway")); err == nil {
				s.Via = a.String()
			} else {
				s.Via = im.gws[r.get("gateway")]
			}
		}
		if s.Via == "" {
			im.skip("static route", s.Network, errors.New("its gateway is not imported"))
			continue
		}
		if im.add("static route", s.Network, func(c *config.Config) {
			// One to the same network, from an earlier import, is replaced.
			if k := slices.IndexFunc(c.Routing.Static, func(o config.StaticRoute) bool { return o.Network == s.Network }); k >= 0 {
				s.ID = c.Routing.Static[k].ID
			}
			c.Routing.Static = append(slices.DeleteFunc(c.Routing.Static, func(o config.StaticRoute) bool { return o.Network == s.Network }), s)
		}) {
			done++
		}
	}
	im.count("Static routes", done, len(routes))
}

func clock(s string) string {
	h, m, _ := strings.Cut(strings.TrimSpace(s), ":")
	a, err1 := strconv.Atoi(h)
	b, err2 := strconv.Atoi(m)
	if err1 != nil || err2 != nil {
		return ""
	}
	return fmt.Sprintf("%02d:%02d", a%24, b)
}

func (im *importer) schedules() {
	list, done := im.f.root.all("schedules/schedule"), 0
	for _, s := range list {
		name := s.get("name")
		out := config.Schedule{ID: config.NewID(), Name: name}
		var why error
		hours := ""
		for _, t := range s.all("timerange") {
			switch {
			case t.get("month") != "" || t.get("day") != "":
				why = errors.New("AiSense schedules repeat by weekday, not by date")
			case hours != "" && hours != t.get("hour"):
				why = errors.New("it has different hours on different days")
			}
			hours = t.get("hour")
			for _, p := range strings.Split(t.get("position"), ",") {
				if d, err := strconv.Atoi(p); err == nil && !slices.Contains(out.Days, d%7) {
					out.Days = append(out.Days, d%7) // pfSense: 1 Monday to 7 Sunday
				}
			}
		}
		from, to, _ := strings.Cut(hours, "-")
		out.From, out.To = clock(from), clock(to)
		slices.Sort(out.Days)
		if why != nil {
			im.skip("schedule", name, why)
			continue
		}
		if i := slices.IndexFunc(im.c.Schedules, func(o config.Schedule) bool { return o.Name == name }); i >= 0 {
			out.ID = im.c.Schedules[i].ID
		}
		if im.add("schedule", name, func(c *config.Config) {
			c.Schedules = slices.DeleteFunc(c.Schedules, func(o config.Schedule) bool { return o.ID == out.ID })
			c.Schedules = append(c.Schedules, out)
		}) {
			im.sched[name] = out.ID
			done++
		}
	}
	im.count("Schedules", done, len(list))
}

func (im *importer) virtualIPs() {
	list, done := im.f.root.all("virtualip/vip"), 0
	for _, v := range list {
		address := v.get("subnet") + "/" + v.get("subnet_bits")
		if mode := v.get("mode"); mode != "ipalias" {
			im.skip("virtual IP", address, fmt.Errorf("AiSense has no virtual IP of type %q", mode))
			continue
		}
		n := config.VirtualIP{Interface: im.at[v.get("interface")], Address: address, Note: v.get("descr")}
		if n.Interface == "" {
			im.skip("virtual IP", address, errors.New("its interface is not imported"))
			continue
		}
		if im.add("virtual IP", address, func(c *config.Config) {
			c.VirtualIPs = slices.DeleteFunc(c.VirtualIPs, func(o config.VirtualIP) bool { return o.Address == address })
			c.VirtualIPs = append(c.VirtualIPs, n)
		}) {
			done++
		}
	}
	im.count("Virtual IPs", done, len(list))
}

// endpoint turns a source or destination into the form AiSense uses.
func (im *importer) endpoint(n *node) (string, error) {
	if n.has("not") {
		return "", errors.New("AiSense cannot say \"everything but\" here")
	}
	return im.where(n)
}

// where is endpoint without its "not", which only rules can say.
func (im *importer) where(n *node) (string, error) {
	if n.has("any") {
		return "any", nil
	}
	if w := n.get("network"); w != "" {
		if w == "(self)" {
			return "self", nil
		}
		if id := im.at[w]; id != "" {
			return id + ":net", nil
		}
		if key, ok := strings.CutSuffix(w, "ip"); ok && im.at[key] != "" {
			return im.at[key] + ":addr", nil
		}
		return "", fmt.Errorf("it names %q, which is not imported", w)
	}
	a := n.get("address")
	if a == "" {
		return "any", nil
	}
	if _, err := netip.ParsePrefix(a); err == nil {
		return a, nil
	}
	if _, err := netip.ParseAddr(a); err == nil {
		return a, nil
	}
	return "@" + a, nil
}

func (im *importer) port(n *node) string {
	p := strings.ReplaceAll(n.get("port"), ":", "-")
	if p == "" {
		return ""
	}
	if _, err := strconv.Atoi(strings.ReplaceAll(p, "-", "")); err != nil {
		return "@" + p
	}
	return p
}

// rule translates one filter rule; a floating one for both directions gives two.
func (im *importer) rule(n *node) ([]config.Rule, error) {
	r := config.Rule{ID: config.NewID(), Enabled: !n.has("disabled"), Log: n.has("log"), Description: n.get("descr")}
	switch t := n.get("type"); t {
	case "", "pass":
		r.Action = "pass"
	case "block", "reject":
		r.Action = t
	default:
		return nil, fmt.Errorf("AiSense has no %q rule", t)
	}
	switch n.get("ipprotocol") {
	case "", "inet":
		r.Family = "4"
	case "inet6":
		r.Family = "6"
	}
	switch p := n.get("protocol"); p {
	case "", "any":
		r.Proto = "any"
	case "tcp", "udp", "tcp/udp":
		r.Proto = p
	case "icmp":
		if t := n.get("icmptype"); t == "echoreq" && r.Action == "pass" {
			im.note(false, "Rule \"{0}\" allowed only ping in pfSense; here it allows every kind of ICMP.", ruleName(n))
		} else if t != "" && t != "any" {
			return nil, errors.New("AiSense cannot choose single kinds of ICMP")
		}
		r.Proto = "icmp"
	default:
		return nil, fmt.Errorf("AiSense has no rule for protocol %q", p)
	}
	for _, x := range []string{"os", "tagged", "dscp", "vlanprio", "tcpflags1"} {
		if n.get(x) != "" {
			return nil, fmt.Errorf("it also looks at %q, which AiSense cannot", x)
		}
	}
	var err error
	for _, e := range []struct {
		from string
		to   *string
		not  *bool
	}{{"source", &r.Src, &r.SrcNot}, {"destination", &r.Dst, &r.DstNot}} {
		x := n.one(e.from)
		if *e.to, err = im.where(x); err != nil {
			return nil, err
		}
		if *e.not = x.has("not"); *e.not && *e.to == "any" {
			return nil, errors.New("it matches nothing: \"everything but\" anything")
		}
	}
	r.SrcPort, r.DstPort = im.port(n.one("source")), im.port(n.one("destination"))
	r.Limits = im.limits(n)
	if g := n.get("gateway"); g != "" {
		if r.Gateway = im.gws[g]; r.Gateway == "" {
			return nil, fmt.Errorf("it sends by the gateway %q, which is not imported", g)
		}
	}
	if s := n.get("sched"); s != "" {
		if r.Schedule = im.sched[s]; r.Schedule == "" {
			return nil, fmt.Errorf("its schedule %q is not imported", s)
		}
	}
	if n.get("floating") != "yes" {
		if r.Interface = im.at[n.get("interface")]; r.Interface == "" {
			return nil, errNotChosen
		}
		return []config.Rule{r}, nil
	}
	if !n.has("quick") {
		return nil, errors.New("a floating rule without \"quick\" lets a later rule win; AiSense cannot do that")
	}
	r.Interface = config.Floating
	if list := n.get("interface"); list != "" && list != "any" {
		for _, k := range strings.Split(list, ",") {
			if im.at[k] == "" {
				return nil, fmt.Errorf("it names %q, which is not imported", k)
			}
			r.Ifaces = append(r.Ifaces, im.at[k])
		}
	}
	switch n.get("direction") {
	case "out":
		r.Out = true
	case "", "any":
		out := r
		out.ID, out.Out = config.NewID(), true
		return []config.Rule{r, out}, nil
	}
	return []config.Rule{r}, nil
}

var errNotChosen = errors.New("interface not imported")

func ruleName(n *node) string {
	if d := n.get("descr"); d != "" {
		return d
	}
	return n.get("type") + " " + n.get("interface") + " " + n.get("protocol")
}

// linked says whether a filter rule only exists for a port forward.
func linked(n *node) bool { return n.get("associated-rule-id") != "" }

func (im *importer) rules() {
	done, of := 0, 0
	for _, n := range im.f.root.all("filter/rule") {
		if linked(n) {
			continue
		}
		list, err := im.rule(n)
		if err == errNotChosen {
			continue
		}
		of++
		if err == nil {
			err = im.try(func(c *config.Config) {
				// Floating rules belong to no interface and so are not cleared
				// for one: the same rule from an earlier import is replaced.
				c.Rules = append(slices.DeleteFunc(c.Rules, func(o config.Rule) bool {
					return o.Interface == "float" && slices.ContainsFunc(list, func(r config.Rule) bool { r.ID = o.ID; return reflect.DeepEqual(r, o) })
				}), list...)
			})
		}
		if err == nil {
			done++
			continue
		}
		im.skip("rule", ruleName(n), err)
		if t := n.get("type"); (t == "block" || t == "reject") && !n.has("disabled") {
			im.note(true, "\"{0}\" blocked traffic in pfSense. Without it, a later rule may let that traffic through: add it by hand before applying.", ruleName(n))
		}
	}
	im.count("Rules", done, of)
}

// passing finds the rules that let a port forward through in pfSense.
func (im *importer) passing(f *node) (out []*node) {
	id := f.get("associated-rule-id")
	for _, r := range im.f.root.all("filter/rule") {
		switch {
		case id != "" && r.get("associated-rule-id") == id:
			return []*node{r}
		case !linked(r) && !r.has("disabled") && (r.get("type") == "pass" || r.get("type") == "") && r.get("interface") == f.get("interface") &&
			r.get("destination/address") == f.get("target"):
			out = append(out, r)
		}
	}
	return out
}

// single is the one value of an alias, or the text itself.
func (im *importer) single(s string) string {
	if a := im.c.Alias(s); a != nil && len(a.Values) == 1 {
		return a.Values[0]
	}
	return s
}

func (im *importer) forward(f *node) (list []config.PortForward, err error) {
	p := config.PortForward{Enabled: !f.has("disabled"), Interface: im.at[f.get("interface")], Proto: f.get("protocol"), Description: f.get("descr")}
	// pfSense keeps the limits on the filter rule that goes with the forward.
	if id := f.get("associated-rule-id"); id != "" {
		for _, n := range im.f.root.all("filter/rule") {
			if n.get("associated-rule-id") == id {
				p.Limits = im.limits(n)
			}
		}
	}
	if p.Interface == "" {
		return nil, errNotChosen
	}
	if f.has("nordr") {
		return nil, errors.New("AiSense has no \"do not forward\" entry")
	}
	if p.Src, err = im.endpoint(f.one("source")); err != nil {
		return nil, err
	}
	if im.port(f.one("source")) != "" {
		return nil, errors.New("AiSense cannot choose by the source port")
	}
	dst := f.one("destination")
	if a := dst.get("address"); a != "" {
		i := im.c.Iface(p.Interface)
		switch {
		case slices.ContainsFunc(im.c.VirtualIPs, func(v config.VirtualIP) bool {
			return v.Interface == p.Interface && strings.HasPrefix(v.Address, a+"/")
		}):
			p.To = a
		case !strings.HasPrefix(i.Address, a+"/"):
			return nil, fmt.Errorf("%q is not an imported address of that interface", a)
		}
	} else if w := dst.get("network"); w != "" && w != f.get("interface")+"ip" {
		return nil, fmt.Errorf("it forwards what goes to %q", w)
	}
	p.Target = im.single(f.get("target"))
	ports := []string{strings.ReplaceAll(dst.get("port"), ":", "-")}
	local := im.single(f.get("local-port"))
	if a := im.c.Alias(ports[0]); a != nil && a.Type == "port" {
		ports = a.Values
		if local == a.Name {
			local = ""
		}
	}
	for _, port := range ports {
		one := p
		one.ID, one.Port = config.NewID(), port
		first, _, isRange := strings.Cut(port, "-")
		switch {
		case local == "" || local == port || local == first:
		case isRange:
			return nil, errors.New("a range of ports cannot move to other port numbers")
		case len(ports) > 1:
			return nil, errors.New("several ports cannot move to one port")
		default:
			one.TargetPort = local
		}
		list = append(list, one)
	}
	// The system setting applies where the entry says nothing.
	reflect := f.get("natreflection") == "enable" || f.get("natreflection") == "purenat" ||
		f.get("natreflection") == "" && !im.f.root.has("system/disablenatreflection")
	for i := range list {
		list[i].Reflection = reflect
	}
	return list, nil
}

func (im *importer) forwards() {
	done, of := 0, 0
	for _, f := range im.f.root.all("nat/rule") {
		name := f.get("descr")
		if name == "" {
			name = f.get("destination/port") + " → " + f.get("target")
		}
		list, err := im.forward(f)
		if err == errNotChosen {
			continue
		}
		of++
		if err != nil {
			im.skip("port forward", name, err)
			continue
		}
		// pfSense needs a rule to let a forward through, AiSense does not. So
		// what that rule limited has to go into the forward itself.
		if f.get("associated-rule-id") != "pass" {
			sources := map[string]bool{}
			var bad error
			on := false
			for _, r := range im.passing(f) {
				src, err := im.endpoint(r.one("source"))
				if err != nil || r.get("sched") != "" {
					bad = errors.New("its rule limits it in a way a port forward cannot")
				}
				sources[src] = true
				on = on || !r.has("disabled") && (r.get("type") == "pass" || r.get("type") == "")
			}
			var only string
			for s := range sources {
				only = s
			}
			switch {
			case bad == nil && !on:
				bad = errors.New("pfSense had no rule letting it through")
			case bad == nil && len(sources) > 1:
				bad = errors.New("several rules let different sources through")
			case bad == nil && only != "any" && list[0].Src != "any" && list[0].Src != only:
				bad = errors.New("the entry and its rule name different sources")
			}
			for i := range list {
				if bad != nil {
					list[i].Enabled = false
				} else if list[i].Src == "any" {
					list[i].Src = only
				}
			}
			if bad != nil && !f.has("disabled") {
				im.note(true, "Port forward \"{0}\" is imported switched off: {1}. Check its source before switching it on.", name, bad.Error())
			}
		}
		if im.add("port forward", name, func(c *config.Config) { c.PortForwards = append(c.PortForwards, list...) }) {
			done++
		}
	}
	im.count("Port forwards", done, of)
	if done > 0 && slices.ContainsFunc(im.c.Rules, func(r config.Rule) bool {
		i := im.c.Iface(r.Interface)
		return i != nil && i.Type == "wan" && r.Action != "pass"
	}) {
		im.note(true, "Block rules on WAN do not apply to port forwards in AiSense. To keep someone out of a forward, limit its source, or use a floating rule.")
	}
}

func (im *importer) outbound() {
	mode := map[string]string{"": "", "automatic": "", "hybrid": "hybrid", "advanced": "manual", "disabled": "off"}[im.f.root.get("nat/outbound/mode")]
	done, of := 0, 0
	if mode == "hybrid" || mode == "manual" {
		for _, n := range im.f.root.all("nat/outbound/rule") {
			o := config.Outbound{ID: config.NewID(), Enabled: !n.has("disabled"), Interface: im.at[n.get("interface")], NoNAT: n.has("nonat"), Description: n.get("descr")}
			if o.Interface == "" {
				continue
			}
			of++
			name := n.get("descr")
			if name == "" {
				name = n.get("source/network") + " → " + n.get("interface")
			}
			src, dst := n.one("source"), n.one("destination")
			var err error
			// Here "network" holds an address as it is.
			if o.Src = src.get("network"); o.Src == "" || o.Src == "any" {
				o.Src = "any"
			} else if _, e := netip.ParsePrefix(o.Src); e != nil {
				o.Src = "@" + o.Src
			}
			if o.Dst, err = im.endpoint(dst); err == nil {
				switch t := n.get("target"); {
				case t == "" || t == n.get("interface")+"ip":
				default:
					o.To = t
				}
				if n.get("dstport") != "" || n.get("sourceport") != "" {
					err = errors.New("AiSense cannot choose by port here")
				}
			}
			if err == nil {
				err = im.try(func(c *config.Config) { c.NAT.Rules = append(c.NAT.Rules, o) })
			}
			if err != nil {
				im.skip("outbound NAT", name, err)
				continue
			}
			done++
		}
	}
	if mode == "manual" && done < of {
		mode = "hybrid"
		im.note(true, "Outbound NAT was manual in pfSense but not every entry could be imported, so automatic entries are kept as well. Otherwise some networks might lose the Internet.")
	}
	if im.f.root.has("nat/outbound/mode") {
		im.add("outbound NAT", "mode", func(c *config.Config) { c.NAT.Outbound = mode })
	}
	im.count("Outbound NAT", done, of)
}

func (im *importer) oneToOne() {
	done, of := 0, 0
	for _, n := range im.f.root.all("nat/onetoone") {
		o := config.OneToOne{ID: config.NewID(), Enabled: !n.has("disabled"), Interface: im.at[n.get("interface")], External: n.get("external"), Description: n.get("descr")}
		if o.Interface == "" {
			continue
		}
		of++
		o.Internal, _, _ = strings.Cut(n.get("source/address"), "/")
		if d := n.one("destination"); d != nil && !d.has("any") {
			im.skip("1:1 NAT", o.External, errors.New("AiSense maps it for every destination only"))
			continue
		}
		// pfSense maps any address; here it must be one of the interface.
		with := func(c *config.Config) { c.NAT.OneToOne = append(c.NAT.OneToOne, o) }
		err := im.try(with) // keeps what works
		if err != nil {
			vip := config.VirtualIP{Interface: o.Interface, Address: o.External + "/32", Note: o.Description}
			if im.try(func(c *config.Config) { c.VirtualIPs = append(c.VirtualIPs, vip); with(c) }) == nil {
				err = nil
				im.note(false, "{0} was added as a virtual IP, for its 1:1 NAT.", o.External)
			}
		}
		if err != nil {
			im.skip("1:1 NAT", o.External, err)
			continue
		}
		done++
	}
	im.count("1:1 NAT", done, of)
}

func (im *importer) dns() {
	sys := im.f.root.one("system")
	var servers []string
	for _, s := range sys.all("dnsserver") {
		if a := strings.TrimSpace(s.Text); net.ParseIP(a) != nil {
			servers = append(servers, a)
		}
	}
	if len(servers) > 0 {
		im.add("DNS server", strings.Join(servers, " "), func(c *config.Config) { c.DNS.Upstreams = servers })
	}
	svc := im.f.root.one("unbound")
	if svc != nil && svc.has("enable") {
		recursive, dnssec := !svc.has("forwarding"), svc.has("dnssec")
		im.add("DNS resolver", "unbound", func(c *config.Config) { c.DNS.Recursive, c.DNS.DNSSEC = recursive, dnssec })
	} else {
		svc = im.f.root.one("dnsmasq")
	}
	if d := sys.get("domain"); d != "" && d != "home.arpa" && d != "localdomain" {
		im.add("domain name", d, func(c *config.Config) { c.DNS.Domain = d })
	}
	done, of := 0, 0
	for _, h := range svc.all("hosts") {
		// The entry and the other names pfSense lists under it.
		for k, x := range append([]*node{h}, h.all("aliases/item")...) {
			name := strings.Trim(x.get("host")+"."+x.get("domain"), ".")
			if name == "" || k > 0 && x.get("host") == "" {
				continue
			}
			for _, ip := range strings.Split(h.get("ip"), ",") {
				of++
				n := config.HostName{Name: name, IP: strings.TrimSpace(ip), Note: h.get("descr")}
				if im.add("DNS name", name, func(c *config.Config) {
					c.DNS.Hosts = slices.DeleteFunc(c.DNS.Hosts, func(o config.HostName) bool { return o.Name == n.Name && o.IP == n.IP })
					c.DNS.Hosts = append(c.DNS.Hosts, n)
				}) {
					done++
				}
			}
		}
	}
	im.count("DNS names", done, of)
	done, of = 0, 0
	for _, d := range svc.all("domainoverrides") {
		if d.get("domain") == "" {
			continue
		}
		of++
		n := config.Forward{Domain: d.get("domain"), IP: d.get("ip"), Note: d.get("descr")}
		if im.add("DNS domain", n.Domain, func(c *config.Config) {
			c.DNS.Domains = slices.DeleteFunc(c.DNS.Domains, func(o config.Forward) bool { return o.Domain == n.Domain && o.IP == n.IP })
			c.DNS.Domains = append(c.DNS.Domains, n)
		}) {
			done++
		}
	}
	im.count("DNS domains", done, of)
}

func (im *importer) ddns() {
	list, done := im.f.root.all("dyndnses/dyndns"), 0
	for _, n := range list {
		host, domain, typ := n.get("host"), n.get("domainname"), n.get("type")
		full := host
		switch {
		case host == "@" || host == "":
			full = domain
		case domain != "":
			full = host + "." + domain
		}
		typ, six := strings.CutSuffix(typ, "-v6")
		provider := map[string]string{"cloudflare": "cloudflare", "duckdns": "duckdns", "noip": "noip", "noip-free": "noip", "dynu": "dynu", "dyndns": "dyndns", "dyndns-static": "dyndns", "custom": "custom"}[typ]
		if provider == "" {
			im.skip("dynamic DNS", full, fmt.Errorf("AiSense has no provider %q", typ))
			continue
		}
		secret, err := base64.StdEncoding.DecodeString(n.get("password"))
		if err != nil {
			im.skip("dynamic DNS", full, errors.New("its password could not be read"))
			continue
		}
		d := config.DynDNS{ID: config.NewID(), Disabled: !n.has("enable"), Provider: provider, Interface: im.at[n.get("interface")], IPv6: six, Host: full, Password: string(secret)}
		switch provider {
		case "cloudflare":
			d.Zone = domain
		case "duckdns":
		case "custom":
			d.User, d.URL = n.get("username"), strings.ReplaceAll(n.get("updateurl"), "%IP%", "{ip}")
		default:
			d.User = n.get("username")
		}
		if d.Interface == "" {
			im.skip("dynamic DNS", full, errors.New("its interface is not imported"))
			continue
		}
		if im.add("dynamic DNS", full, func(c *config.Config) {
			c.DDNS = slices.DeleteFunc(c.DDNS, func(o config.DynDNS) bool { return o.Host == full && o.Provider == provider && o.IPv6 == six })
			c.DDNS = append(c.DDNS, d)
		}) {
			done++
		}
	}
	im.count("Dynamic DNS", done, len(list))
}

func (im *importer) system() {
	sys := im.f.root.one("system")
	if h := sys.get("hostname"); h != "" {
		im.add("host name", h, func(c *config.Config) { c.Hostname = h })
	}
	if z := sys.get("timezone"); z != "" {
		im.add("time zone", z, func(c *config.Config) { c.Time.Zone = z })
	}
	if s := strings.Fields(sys.get("timeservers")); len(s) > 0 {
		im.add("time server", strings.Join(s, " "), func(c *config.Config) { c.Time.Servers = s })
	}
}

// leftOut names what the file has that the import does not take over.
func (im *importer) leftOut() {
	root := im.f.root
	var out []string
	for _, x := range []struct {
		name string
		has  bool
	}{
		{"SNMP", root.has("snmpd/enable")},
	} {
		if x.has {
			out = append(out, x.name)
		}
	}
	for _, p := range root.all("installedpackages/package") {
		out = append(out, p.get("name"))
	}
	if len(root.all("system/user")) > 1 {
		im.note(true, "Users of pfSense are never imported: add the ones you need by hand under Users.")
	}
	if len(root.all("cert")) > 1 {
		im.note(false, "Certificates that no VPN uses are not imported.")
	}
	if len(out) > 0 {
		im.note(true, "Not imported, set these up by hand: {0}", strings.Join(out, ", "))
	}
	im.note(false, "Passwords of this machine, its web and SSH settings and the management interface are not changed.")
}

// limits are the caps of a rule of pfSense on connections.
func (im *importer) limits(n *node) (l config.Limits) {
	num := func(name string) int {
		v, _ := strconv.Atoi(n.get(name))
		return min(max(v, 0), 1000000)
	}
	l.MaxConn, l.PerSource = num("max"), num("max-src-conn")
	if l.PerSource == 0 {
		l.PerSource = num("max-src-states")
	}
	// So many in so many seconds, told here by the minute.
	if rate, over := num("max-src-conn-rate"), num("max-src-conn-rates"); rate > 0 && over > 0 {
		l.PerMinute = min((rate*60+over-1)/over, 1000000)
	}
	if n.get("max-src-nodes") != "" {
		im.note(true, "Rule \"{0}\" limited the number of source addresses in pfSense; AiSense has no such limit.", ruleName(n))
	}
	return l
}
