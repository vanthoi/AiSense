package pfsense

// What pfSense builds out of its cards: LAGGs, VLANs, bridges and tunnels.

import (
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strconv"
	"strings"

	"aisense/internal/config"
)

func (f *File) bridges() []*node { return f.root.all("bridges/bridged") }
func (f *File) laggs() []*node   { return f.root.all("laggs/lagg") }
func (f *File) tunnels() []*node {
	return append(f.root.all("gres/gre"), f.root.all("gifs/gif")...)
}

func list(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' })
}

func (f *File) iface(key string) *node {
	for _, n := range f.interfaces() {
		if n.XMLName.Local == key {
			return n
		}
	}
	return nil
}

func (f *File) vlan(dev string) *node {
	for _, v := range f.root.all("vlans/vlan") {
		name := v.get("vlanif")
		if name == "" {
			name = v.get("if") + "." + v.get("tag")
		}
		if name == dev {
			return v
		}
	}
	return nil
}

func (f *File) isBridge(dev string) bool {
	return slices.ContainsFunc(f.bridges(), func(b *node) bool { return b.get("bridgeif") == dev })
}

func (f *File) isLagg(dev string) bool {
	return slices.ContainsFunc(f.laggs(), func(l *node) bool { return l.get("laggif") == dev })
}

func tunnelDevice(t *node) string { return t.get("greif") + t.get("gifif") }

func (f *File) isTunnel(dev string) bool {
	return vpnDevice(dev) || dev != "" && slices.ContainsFunc(f.tunnels(), func(t *node) bool { return tunnelDevice(t) == dev })
}

// built reports whether an interface sits on something that is made first: a
// bridge, a LAGG or a VLAN on a LAGG.
func (f *File) built(n *node) bool {
	dev, tag := f.wire(n)
	_ = tag // a VLAN on a LAGG too
	return f.isBridge(dev) || f.isLagg(dev)
}

// member reports whether an interface, or the card or VLAN under it, is a port
// of a bridge.
func (f *File) member(key string) bool {
	n := f.iface(key)
	return slices.ContainsFunc(f.bridges(), func(b *node) bool {
		return slices.ContainsFunc(list(b.get("members")), func(m string) bool {
			return m == key || n != nil && m == n.get("if")
		})
	})
}

// loose are the cards that carry something but are no interface themselves, so
// that the admin has to say which card each one is.
func (f *File) loose() (devs []string, of map[string]string) {
	of = map[string]string{}
	taken := map[string]bool{}
	for _, n := range f.interfaces() {
		if dev, tag := f.wire(n); tag == 0 {
			taken[dev] = true
		}
	}
	add := func(dev, what string) {
		if v := f.vlan(dev); v != nil {
			dev = v.get("if")
		}
		if dev == "" || f.iface(dev) != nil || taken[dev] || of[dev] != "" || f.isLagg(dev) || f.isBridge(dev) || f.isTunnel(dev) {
			return
		}
		of[dev] = what
		devs = append(devs, dev)
	}
	for _, l := range f.laggs() {
		for _, m := range list(l.get("members")) {
			add(m, l.get("laggif"))
		}
	}
	for _, b := range f.bridges() {
		for _, m := range list(b.get("members")) {
			add(m, b.get("bridgeif"))
		}
	}
	for _, v := range f.root.all("vlans/vlan") {
		// A VLAN of an interface gets its card with that interface.
		if !slices.ContainsFunc(f.interfaces(), func(n *node) bool { d, _ := f.wire(n); return d == v.get("if") }) {
			add(v.get("if"), "VLAN "+v.get("tag"))
		}
	}
	return devs, of
}

// physical are the cards of c an import may use.
func physical(c *config.Config) (out []config.Card) {
	for _, i := range c.Interfaces {
		if i.Type != "mgmt" && i.MAC != "" {
			out = append(out, config.Card{MAC: i.MAC, Device: i.Device})
		}
	}
	return append(out, c.Cards...)
}

// links makes the LAGGs, the VLANs that no other step makes, and the bridges.
// It returns what each of their pfSense devices has become.
func (im *importer) links(choose map[string]string) map[string]string {
	f := im.f
	card := map[string]string{} // pfSense card -> MAC
	for _, n := range f.interfaces() {
		dev, _ := f.wire(n)
		kind, to, _ := strings.Cut(choose[n.XMLName.Local], ":")
		switch kind {
		case "card", "vlancard":
			card[dev] = to
		case "if", "vlan":
			if i := im.c.Iface(to); i != nil && i.MAC != "" && !f.built(n) {
				card[dev] = i.MAC
			}
		}
	}
	for key, v := range choose {
		if dev, ok := strings.CutPrefix(key, "dev:"); ok {
			if mac, ok := strings.CutPrefix(v, "card:"); ok {
				card[dev] = mac
			}
		}
	}
	made := map[string]string{} // pfSense device -> ID here

	// target is the interface here that the admin put on a pfSense device.
	target := func(dev string) string {
		for _, n := range f.interfaces() {
			if n.get("if") == dev {
				if id, ok := strings.CutPrefix(choose[n.XMLName.Local], "if:"); ok {
					return id
				}
			}
		}
		return ""
	}
	// move puts that interface on the new port, giving up its card.
	move := func(c *config.Config, id, port string) {
		if i := c.Iface(id); i != nil {
			i.MAC, i.Port = "", port
		}
	}
	unused := func(c *config.Config, macs []string) {
		c.Cards = slices.DeleteFunc(c.Cards, func(k config.Card) bool {
			return slices.ContainsFunc(macs, func(m string) bool { return strings.EqualFold(m, k.MAC) })
		})
	}
	noCard := errors.New("choose a card for every one of its ports")

	done, of := 0, 0
	for _, l := range f.laggs() {
		of++
		dev := l.get("laggif")
		mode := l.get("proto")
		if mode == "roundrobin" {
			mode = "loadbalance"
		}
		var members []string
		missing := false
		for _, m := range list(l.get("members")) {
			missing = missing || card[m] == ""
			members = append(members, card[m])
		}
		if missing {
			im.skip("LAGG", dev, noCard)
			continue
		}
		id := nextID("lagg", 0, func(s string) bool { return im.c.Lagg(s) != nil })
		if im.add("LAGG", dev, func(c *config.Config) {
			move(c, target(dev), id)
			c.Laggs = append(c.Laggs, config.Lagg{ID: id, Members: members, Mode: mode, Description: l.get("descr")})
			unused(c, members)
		}) {
			made[dev] = id
			done++
		}
	}
	if of > 0 {
		im.count("LAGG", done, of)
	}

	done, of = 0, 0
	for _, v := range f.root.all("vlans/vlan") {
		dev := v.get("vlanif")
		if dev == "" {
			dev = v.get("if") + "." + v.get("tag")
		}
		parent, tag := v.get("if"), 0
		tag, _ = strconv.Atoi(v.get("tag"))
		assigned, inBridge := "", false
		for _, n := range f.interfaces() {
			if n.get("if") == dev {
				assigned = n.XMLName.Local
				inBridge = f.member(assigned)
			}
		}
		// The others are made together with their interface.
		if assigned != "" && !inBridge && !f.isLagg(parent) {
			continue
		}
		of++
		on := made[parent]
		if on == "" {
			on = card[parent]
		}
		if on == "" {
			im.skip("VLAN", dev, noCard)
			continue
		}
		k := slices.IndexFunc(im.c.VLANs, func(x config.VLAN) bool { return strings.EqualFold(x.Card, on) && x.Tag == tag })
		if k >= 0 {
			made[dev] = im.c.VLANs[k].ID
			done++
			continue
		}
		id := nextID("vlan", 1, func(s string) bool { return im.c.VLAN(s) != nil })
		if im.add("VLAN", dev, func(c *config.Config) {
			c.VLANs = append(c.VLANs, config.VLAN{ID: id, Card: on, Tag: tag, Description: v.get("descr")})
		}) {
			made[dev] = id
			done++
		}
	}
	if of > 0 {
		im.count("VLANs", done, of)
	}

	done, of = 0, 0
	for _, b := range f.bridges() {
		of++
		dev := b.get("bridgeif")
		var members []string
		missing := false
		for _, m := range list(b.get("members")) {
			d := m
			if n := f.iface(m); n != nil {
				d = n.get("if")
			}
			port := made[d]
			if port == "" {
				port = card[d]
			}
			missing = missing || port == ""
			members = append(members, port)
		}
		if missing {
			im.skip("bridge", dev, noCard)
			continue
		}
		id := nextID("bridge", 0, func(s string) bool { return im.c.Bridge(s) != nil })
		if im.add("bridge", dev, func(c *config.Config) {
			move(c, target(dev), id)
			c.Bridges = append(c.Bridges, config.Bridge{ID: id, Members: members, STP: b.has("enablestp"), Description: b.get("descr")})
			unused(c, members)
		}) {
			made[dev] = id
			done++
		}
	}
	if of > 0 {
		im.count("Bridges", done, of)
		im.note(true, "pfSense can filter on each port of a bridge; AiSense filters on the bridge. Rules of the ports are not imported.")
	}
	return made
}

// greGif makes the tunnels, and the interface pfSense had on one. It comes
// after the interfaces: the near end has to be an address of this firewall.
func (im *importer) greGif(choose map[string]string) {
	done, of := 0, 0
	for _, t := range im.f.tunnels() {
		of++
		dev, kind := tunnelDevice(t), "gre"
		if t.get("gifif") != "" {
			kind = "gif"
		}
		local := ""
		if i := im.c.Iface(im.at[t.get("if")]); i != nil {
			local, _, _ = strings.Cut(i.Address, "/")
		}
		if local == "" {
			im.skip("tunnel", dev, errors.New("the interface it starts from needs a fixed address"))
			continue
		}
		if a, err := netip.ParseAddr(t.get("tunnel-local-addr")); err == nil && a.Is6() {
			im.skip("tunnel", dev, errors.New("it carries IPv6, which the tunnels of AiSense cannot yet"))
			continue
		}
		id := nextID("tunnel", 1, func(s string) bool { return im.c.Tunnel(s) != nil })
		var on *node
		for _, n := range im.f.interfaces() {
			if n.get("if") == dev {
				on = n
			}
		}
		inside, bits := t.get("tunnel-local-addr"), t.get("tunnel-remote-net")
		if bits == "" {
			bits = "30"
		}
		if !im.add("tunnel", dev, func(c *config.Config) {
			c.Tunnels = append(c.Tunnels, config.Tunnel{ID: id, Kind: kind, Local: local, Remote: t.get("remote-addr"), Description: t.get("descr")})
		}) {
			continue
		}
		done++
		if on == nil || choose[on.XMLName.Local] == "" {
			im.note(true, "Tunnel \"{0}\" has no interface: give it one with the address {1}.", dev, inside+"/"+bits)
			continue
		}
		key := on.XMLName.Local
		iid := nextID("opt", 1, func(s string) bool { return im.c.Iface(s) != nil })
		if im.add("interface", label(on), func(c *config.Config) {
			c.Interfaces = append(c.Interfaces, config.Interface{ID: iid, Name: label(on), Device: iid, Type: "lan", Mode: "static",
				Port: id, Address: fmt.Sprintf("%s/%s", inside, bits), Disabled: !on.has("enable")})
		}) {
			im.at[key] = iid
		}
	}
	if of > 0 {
		im.count("Tunnels", done, of)
	}
}
