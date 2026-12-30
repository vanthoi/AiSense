package config

import (
	"errors"
	"fmt"
	"maps"
	"net"
	"net/netip"
	"regexp"
	"slices"
	"strings"

	"aisense/internal/secret"
)

// A port is what an interface sits on: a network card, known by its MAC
// address, or something made from cards: a VLAN or a bridge, known by its ID.
//
// Every device has the name of the role it plays: wan0 may be a card or a VLAN.
// Cards that only carry VLANs or belong to a bridge have no role and are called
// port1, port2...

// Card is a card without a role that something else is built on. Normalize
// keeps this list.
type Card struct {
	Device string `json:"device"`
	MAC    string `json:"mac"`
}

// VLAN is one numbered network among several on the same cable (802.1Q).
type VLAN struct {
	ID          string `json:"id"` // vlan1, vlan2...
	Card        string `json:"card"`
	Tag         int    `json:"tag"`
	Priority    int    `json:"priority,omitempty"` // 802.1p class of what is sent, 0 to 7; 0 is normal
	Description string `json:"description,omitempty"`
}

// Bridge joins cards so that they work like the ports of one switch.
type Bridge struct {
	ID          string   `json:"id"`      // bridge0, bridge1...
	Members     []string `json:"members"` // MAC addresses of cards, or IDs of VLANs
	STP         bool     `json:"stp,omitempty"`
	Description string   `json:"description,omitempty"`
}

// Lagg joins cards into one link to a switch: for more speed, or so that one
// cable may fail. VLANs and interfaces sit on it like on a card.
type Lagg struct {
	ID          string   `json:"id"`      // lagg0, lagg1...
	Members     []string `json:"members"` // MAC addresses of cards
	Mode        string   `json:"mode"`    // lacp | failover | loadbalance
	Description string   `json:"description,omitempty"`
}

// LaggModes are the ways cards can share a link, as the system names them.
var LaggModes = map[string]string{"lacp": "802.3ad", "failover": "active-backup", "loadbalance": "balance-xor"}

func (c *Config) Lagg(id string) *Lagg {
	if k := slices.IndexFunc(c.Laggs, func(v Lagg) bool { return v.ID == id }); k >= 0 {
		return &c.Laggs[k]
	}
	return nil
}

// LaggOf returns the LAGG a card belongs to, or nil.
func (c *Config) LaggOf(port string) *Lagg {
	for k := range c.Laggs {
		if slices.ContainsFunc(c.Laggs[k].Members, func(m string) bool { return strings.EqualFold(m, port) }) {
			return &c.Laggs[k]
		}
	}
	return nil
}

func (c *Config) laggUsed(id string) bool {
	return c.On(id) != nil || c.BridgeOf(id) != nil || slices.ContainsFunc(c.VLANs, func(v VLAN) bool { return v.Card == id })
}

// Tunnel carries a network to one other router, without encryption. An
// interface sits on it like on a card.
type Tunnel struct {
	ID          string `json:"id"`     // tunnel1, tunnel2...
	Kind        string `json:"kind"`   // gre | gif
	Local       string `json:"local"`  // this end, an address of AiSense
	Remote      string `json:"remote"` // the other end
	Description string `json:"description,omitempty"`
}

// TunnelMTU is what fits into each kind of tunnel over an ordinary line.
var TunnelMTU = map[string]int{"gre": 1476, "gif": 1480}

// TunnelModes are the names the system has for the kinds.
var TunnelModes = map[string]string{"gre": "gre", "gif": "ipip"}

func (c *Config) Tunnel(id string) *Tunnel {
	if k := slices.IndexFunc(c.Tunnels, func(v Tunnel) bool { return v.ID == id }); k >= 0 {
		return &c.Tunnels[k]
	}
	return nil
}

// Wireless makes a Wi-Fi card an access point.
type Wireless struct {
	MAC      string `json:"mac"`
	Disabled bool   `json:"disabled,omitempty"`
	SSID     string `json:"ssid"`
	Password string `json:"password"`
	Security string `json:"security"` // wpa2 | wpa3 | mixed
	Country  string `json:"country"`  // two letters; decides which channels are legal
	Band     string `json:"band"`     // 2.4 | 5 | 6
	Standard int    `json:"standard"` // newest Wi-Fi generation to offer: 5 | 6; older devices still connect
	Channel  int    `json:"channel"`
	Width    int    `json:"width"` // MHz: 20, 40, 80 or 160
	Hidden   bool   `json:"hidden,omitempty"`
	Isolate  bool   `json:"isolate,omitempty"` // machines on it cannot reach each other
}

// Group lets one rule apply to several interfaces.
type Group struct {
	ID          string   `json:"id"` // grp1, grp2...
	Name        string   `json:"name"`
	Members     []string `json:"members"`
	Description string   `json:"description,omitempty"`
}

var (
	reVLAN    = regexp.MustCompile(`^vlan[1-9][0-9]{0,2}$`)
	reBridge  = regexp.MustCompile(`^bridge[0-9]{1,2}$`)
	reTunnel  = regexp.MustCompile(`^tunnel[1-9][0-9]?$`)
	reLagg    = regexp.MustCompile(`^lagg[0-9]{1,2}$`)
	reGroup   = regexp.MustCompile(`^grp[1-9][0-9]{0,2}$`)
	reCountry = regexp.MustCompile(`^[A-Z]{2}$`)
)

func (c *Config) VLAN(id string) *VLAN {
	if k := slices.IndexFunc(c.VLANs, func(v VLAN) bool { return v.ID == id }); k >= 0 {
		return &c.VLANs[k]
	}
	return nil
}

func (c *Config) Bridge(id string) *Bridge {
	if k := slices.IndexFunc(c.Bridges, func(v Bridge) bool { return v.ID == id }); k >= 0 {
		return &c.Bridges[k]
	}
	return nil
}

func (c *Config) Group(id string) *Group {
	if k := slices.IndexFunc(c.Groups, func(v Group) bool { return v.ID == id }); k >= 0 {
		return &c.Groups[k]
	}
	return nil
}

func (c *Config) WiFi(mac string) *Wireless {
	if k := slices.IndexFunc(c.Wireless, func(v Wireless) bool { return strings.EqualFold(v.MAC, mac) }); k >= 0 {
		return &c.Wireless[k]
	}
	return nil
}

// On returns the interface that sits directly on a port, or nil.
func (c *Config) On(port string) *Interface {
	for k := range c.Interfaces {
		if i := &c.Interfaces[k]; port != "" && (i.Port == port || i.Port == "" && strings.EqualFold(i.MAC, port)) {
			return i
		}
	}
	return nil
}

// BridgeOf returns the bridge a port belongs to, or nil.
func (c *Config) BridgeOf(port string) *Bridge {
	for k := range c.Bridges {
		if slices.ContainsFunc(c.Bridges[k].Members, func(m string) bool { return strings.EqualFold(m, port) }) {
			return &c.Bridges[k]
		}
	}
	return nil
}

// Device returns the name a port has in the system.
func (c *Config) Device(port string) string {
	if i := c.On(port); i != nil {
		return i.Device
	}
	for _, k := range c.Cards {
		if strings.EqualFold(k.MAC, port) {
			return k.Device
		}
	}
	return port // a VLAN in a bridge has its own ID as its name
}

// CardNames returns the name each card has to have, by its MAC address.
func (c *Config) CardNames() map[string]string {
	m := map[string]string{}
	for _, i := range c.Interfaces {
		if i.MAC != "" {
			m[strings.ToLower(i.MAC)] = i.Device
		}
	}
	for _, k := range c.Cards {
		m[strings.ToLower(k.MAC)] = k.Device
	}
	return m
}

// Virtual describes the devices that are no cards, by name. A device whose
// description changes has to be made again.
func (c *Config) Virtual() map[string]string {
	m := map[string]string{}
	for _, l := range c.Laggs {
		if c.laggUsed(l.ID) {
			m[c.Device(l.ID)] = "bond " + LaggModes[l.Mode]
		}
	}
	for _, t := range c.Tunnels {
		if c.On(t.ID) != nil {
			m[c.Device(t.ID)] = TunnelModes[t.Kind] + " " + t.Local + " " + t.Remote
		}
	}
	for _, v := range c.VLANs {
		if c.On(v.ID) != nil || c.BridgeOf(v.ID) != nil {
			own := ""
			if i := c.On(v.ID); i != nil && i.CloneMAC != "" {
				own = " " + i.WireMAC()
			}
			m[c.Device(v.ID)] = fmt.Sprintf("vlan %d %s%s", v.Tag, strings.ToLower(v.Card), own)
		}
	}
	for _, b := range c.Bridges {
		if c.On(b.ID) != nil {
			m[c.Device(b.ID)] = "bridge"
		}
	}
	return m
}

// Masters returns the bridge device of each device that belongs to one.
func (c *Config) Masters() map[string]string {
	m := map[string]string{}
	for _, l := range c.Laggs {
		if c.laggUsed(l.ID) {
			for _, x := range l.Members {
				m[c.Device(x)] = c.Device(l.ID)
			}
		}
	}
	for _, b := range c.Bridges {
		if c.On(b.ID) != nil {
			for _, x := range b.Members {
				m[c.Device(x)] = c.Device(b.ID)
			}
		}
	}
	return m
}

// PortMTU is the MTU to set on a card or VLAN, or 0 for the default: what is
// built on it must fit.
func (c *Config) PortMTU(port string) int {
	m := 0
	if i := c.On(port); i != nil && !i.Disabled {
		m = i.CardMTU()
	}
	if b := c.BridgeOf(port); b != nil {
		if i := c.On(b.ID); i != nil && !i.Disabled {
			m = max(m, i.CardMTU())
		}
	}
	if l := c.LaggOf(port); l != nil {
		m = max(m, c.PortMTU(l.ID))
	}
	for _, v := range c.VLANs {
		if strings.EqualFold(v.Card, port) {
			if n := c.PortMTU(v.ID); n != 0 {
				m = max(m, n, 1500)
			}
		}
	}
	return m
}

// nameCards gives cards without a role a name, and forgets those that nothing
// needs any more.
func (c *Config) nameCards() {
	need := map[string]bool{}
	for _, v := range c.VLANs {
		if strings.Contains(v.Card, ":") {
			need[strings.ToLower(v.Card)] = true
		}
	}
	for _, l := range c.Laggs {
		for _, m := range l.Members {
			need[strings.ToLower(m)] = true
		}
	}
	for _, b := range c.Bridges {
		for _, m := range b.Members {
			if strings.Contains(m, ":") {
				need[strings.ToLower(m)] = true
			}
		}
	}
	for _, w := range c.Wireless {
		need[strings.ToLower(w.MAC)] = true
	}
	for _, i := range c.Interfaces {
		delete(need, strings.ToLower(i.MAC))
	}
	var out []Card
	names := map[string]bool{}
	for _, k := range c.Cards {
		if m := strings.ToLower(k.MAC); need[m] && !names[k.Device] {
			delete(need, m)
			names[k.Device] = true
			out = append(out, k)
		}
	}
	for _, m := range slices.Sorted(maps.Keys(need)) {
		n := 1
		for names[fmt.Sprintf("port%d", n)] {
			n++
		}
		d := fmt.Sprintf("port%d", n)
		names[d] = true
		out = append(out, Card{d, m})
	}
	c.Cards = out
}

func cardMAC(s string) bool {
	m, err := net.ParseMAC(s)
	return err == nil && reMAC.MatchString(s) && m[0]&1 == 0 && m.String() != "00:00:00:00:00:00"
}

func (c *Config) validatePorts() error {
	ids, tags := map[string]bool{}, map[string]bool{}
	for _, v := range c.VLANs {
		if !reVLAN.MatchString(v.ID) || ids[v.ID] {
			return fmt.Errorf("VLAN ID %q is invalid or duplicated", v.ID)
		}
		ids[v.ID] = true
		if v.Tag < 1 || v.Tag > 4094 {
			return fmt.Errorf("the VLAN number %d must be between 1 and 4094", v.Tag)
		}
		if v.Priority < 0 || v.Priority > 7 {
			return fmt.Errorf("VLAN %d: the priority must be between 0 and 7, not %d", v.Tag, v.Priority)
		}
		if !cardMAC(v.Card) && c.Lagg(v.Card) == nil {
			return fmt.Errorf("VLAN %d: choose a network card", v.Tag)
		}
		if k := fmt.Sprint(strings.ToLower(v.Card), v.Tag); tags[k] {
			return fmt.Errorf("VLAN %d exists twice on the same card", v.Tag)
		} else {
			tags[k] = true
		}
		if c.WiFi(v.Card) != nil {
			return fmt.Errorf("VLAN %d: a Wi-Fi card cannot carry VLANs", v.Tag)
		}
		// A LAN port without an address may carry VLANs; it is switched on and
		// given nothing. A WAN or management card left to the system may not.
		if i := c.On(v.Card); i != nil && i.Mode == "external" && i.Type != "lan" {
			return fmt.Errorf("VLAN %d: %s is not managed by AiSense, give it a connection type first", v.Tag, i.Name)
		}
		if err := plainText("description", v.Description); err != nil {
			return err
		}
	}
	member := map[string]bool{}
	for _, l := range c.Laggs {
		if !reLagg.MatchString(l.ID) || ids[l.ID] {
			return fmt.Errorf("LAGG ID %q is invalid or duplicated", l.ID)
		}
		ids[l.ID] = true
		if LaggModes[l.Mode] == "" {
			return fmt.Errorf("%s: unknown mode %q", l.ID, l.Mode)
		}
		if len(l.Members) == 0 {
			return fmt.Errorf("%s: choose at least one port", l.ID)
		}
		for _, m := range l.Members {
			k := strings.ToLower(m)
			if !cardMAC(m) || c.WiFi(m) != nil {
				return fmt.Errorf("%s: %q is not a network card that can be joined", l.ID, m)
			}
			if member[k] {
				return fmt.Errorf("%s: port %s is used twice", l.ID, c.Device(m))
			}
			member[k] = true
			if i := c.On(m); i != nil {
				return fmt.Errorf("%s: the port is still used by %s. Give %s the LAGG or another port first", l.ID, i.Name, i.Name)
			}
			if slices.ContainsFunc(c.VLANs, func(v VLAN) bool { return strings.EqualFold(v.Card, m) }) {
				return fmt.Errorf("%s: port %s carries a VLAN, put the VLAN on the LAGG", l.ID, c.Device(m))
			}
		}
		if err := plainText("description", l.Description); err != nil {
			return err
		}
	}
	for _, b := range c.Bridges {
		if !reBridge.MatchString(b.ID) || ids[b.ID] {
			return fmt.Errorf("bridge ID %q is invalid or duplicated", b.ID)
		}
		ids[b.ID] = true
		if len(b.Members) == 0 {
			return fmt.Errorf("%s: choose at least one port", b.ID)
		}
		for _, m := range b.Members {
			if !cardMAC(m) && c.VLAN(m) == nil {
				return fmt.Errorf("%s: %q is neither a network card nor a VLAN", b.ID, m)
			}
			if k := strings.ToLower(m); member[k] {
				return fmt.Errorf("%s: port %s is already in a bridge", b.ID, c.Device(m))
			} else {
				member[k] = true
			}
			if i := c.On(m); i != nil {
				return fmt.Errorf("%s: the port is still used by %s. Give %s the bridge or another port first", b.ID, i.Name, i.Name)
			}
		}
		if err := plainText("description", b.Description); err != nil {
			return err
		}
	}
	ends := map[string]bool{}
	for _, t := range c.Tunnels {
		if !reTunnel.MatchString(t.ID) || ids[t.ID] {
			return fmt.Errorf("tunnel ID %q is invalid or duplicated", t.ID)
		}
		ids[t.ID] = true
		if TunnelMTU[t.Kind] == 0 {
			return fmt.Errorf("tunnel %s: unknown kind %q", t.ID, t.Kind)
		}
		local, err := netip.ParseAddr(t.Local)
		if err != nil || !local.Is4() || !slices.ContainsFunc(c.Interfaces, func(i Interface) bool { return c.ownAddress(i.ID, local, false) }) {
			return fmt.Errorf("tunnel %s: %q is not a fixed address of this firewall", t.ID, t.Local)
		}
		remote, err := netip.ParseAddr(t.Remote)
		if err != nil || !remote.Is4() || !remote.IsGlobalUnicast() || remote == local {
			return fmt.Errorf("tunnel %s: %q is not the address of another router", t.ID, t.Remote)
		}
		if ends[t.Kind+t.Remote] {
			return fmt.Errorf("there are two tunnels of one kind to %s", t.Remote)
		}
		ends[t.Kind+t.Remote] = true
		if err := plainText("description", t.Description); err != nil {
			return err
		}
	}
	used := map[string]string{}
	for _, i := range c.Interfaces {
		if i.Port == "" {
			continue
		}
		if c.Tunnel(i.Port) != nil && (i.Type != "lan" || i.Mode != "static") {
			return fmt.Errorf("interface %s: one on a tunnel is a local network with a static address", i.Name)
		}
		if c.VLAN(i.Port) == nil && c.Bridge(i.Port) == nil && c.Lagg(i.Port) == nil && c.Tunnel(i.Port) == nil {
			return fmt.Errorf("interface %s: port %q does not exist", i.Name, i.Port)
		}
		if i.MAC != "" {
			return fmt.Errorf("interface %s has both a card and port %q", i.Name, i.Port)
		}
		if o := used[i.Port]; o != "" {
			return fmt.Errorf("%s and %s have the same port", o, i.Name)
		}
		used[i.Port] = i.Name
		if i.Mode == "external" {
			return fmt.Errorf("interface %s: choose how it gets its address; one on a VLAN or bridge cannot be left unmanaged", i.Name)
		}
	}
	names := map[string]bool{}
	for _, i := range c.Interfaces {
		names[i.Device] = true
	}
	for _, k := range c.Cards {
		if !cardMAC(k.MAC) || !cardDevice(k.Device) || names[k.Device] {
			return fmt.Errorf("network card %s (%s) is invalid or duplicated", k.Device, k.MAC)
		}
		names[k.Device] = true
	}
	radios := map[string]bool{}
	for _, w := range c.Wireless {
		if m := strings.ToLower(w.MAC); !cardMAC(w.MAC) || radios[m] {
			return fmt.Errorf("Wi-Fi card %q is invalid or duplicated", w.MAC)
		} else {
			radios[m] = true
		}
		if err := w.validate(); err != nil {
			return fmt.Errorf("Wi-Fi %q: %w", w.SSID, err)
		}
		if i := c.On(w.MAC); i != nil && i.Type == "wan" {
			return errors.New("a Wi-Fi access point cannot be WAN")
		}
	}
	names = map[string]bool{}
	for _, g := range c.Groups {
		if !reGroup.MatchString(g.ID) || ids[g.ID] {
			return fmt.Errorf("group ID %q is invalid or duplicated", g.ID)
		}
		ids[g.ID] = true
		if n := strings.ToLower(strings.TrimSpace(g.Name)); n == "" || names[n] {
			return errors.New("every interface group needs a name of its own")
		} else {
			names[n] = true
		}
		if err := errors.Join(plainText("name", g.Name), plainText("description", g.Description)); err != nil {
			return err
		}
		if len(g.Members) == 0 {
			return fmt.Errorf("group %s: choose at least one interface", g.Name)
		}
		seen := map[string]bool{}
		for _, m := range g.Members {
			if c.Iface(m) == nil || seen[m] {
				return fmt.Errorf("group %s: interface %q does not exist or is there twice", g.Name, m)
			}
			seen[m] = true
		}
	}
	return nil
}

// cardDevice is true for a name a card can have: the machine's own, such as
// enp5s0f0, or "port1" where it has none yet.
func cardDevice(d string) bool {
	return reDevice.MatchString(d) && d != "lo" && d != VPNDevice && !slices.Contains(PPPNames(), d)
}

// Channels lists what can be chosen for each band. Those of 5 GHz between 52
// and 144 are left out: there an access point must listen for radar and go
// silent, sometimes for minutes.
var Channels = map[string][]int{"2.4": {1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13}, "5": {36, 40, 44, 48, 149, 153, 157, 161},
	// Where devices look first at 6 GHz. Above 93 not every country allows them.
	"6": {5, 21, 37, 53, 69, 85, 101, 117, 133, 149, 165, 181, 197, 213}}

func (w Wireless) validate() error {
	if len(w.SSID) < 1 || len(w.SSID) > 32 {
		return errors.New("the network name must have 1 to 32 characters")
	}
	if err := plainText("network name", w.SSID); err != nil {
		return err
	}
	if !secret.Sealed(w.Password) && (len(w.Password) < 8 || len(w.Password) > 63) {
		return errors.New("the password must have 8 to 63 characters")
	}
	for _, r := range w.Password {
		if r < 0x20 || r > 0x7e {
			return errors.New("the password may only contain unaccented letters, digits and signs")
		}
	}
	if w.Security != "wpa2" && w.Security != "wpa3" && w.Security != "mixed" {
		return fmt.Errorf("invalid security %q", w.Security)
	}
	if !reCountry.MatchString(w.Country) {
		return errors.New("choose the country; the law decides which channels may be used")
	}
	if !slices.Contains(Channels[w.Band], w.Channel) {
		return fmt.Errorf("channel %d does not belong to %s GHz", w.Channel, w.Band)
	}
	if w.Standard != 5 && w.Standard != 6 {
		return fmt.Errorf("invalid Wi-Fi generation %d", w.Standard)
	}
	if w.Band == "6" && (w.Standard != 6 || w.Security != "wpa3") {
		return errors.New("6 GHz exists only with Wi-Fi 6 or newer and WPA3")
	}
	if w.Width != 20 && w.Width != 40 && !(w.Width == 80 && w.Band != "2.4") && !(w.Width == 160 && w.Band == "6") {
		return fmt.Errorf("a channel width of %d MHz is not possible with %s GHz", w.Width, w.Band)
	}
	return nil
}
