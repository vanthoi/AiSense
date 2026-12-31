package config

import (
	"errors"
	"fmt"
	"net/netip"
	"regexp"
	"slices"
)

// HA is a pair of AiSense machines: the one in charge holds the shared
// addresses, the other takes them over when it fails.
type HA struct {
	Enabled   bool   `json:"enabled,omitempty"`
	Role      string `json:"role,omitempty"`      // primary | secondary
	Interface string `json:"interface,omitempty"` // ID of the link between the two
	Peer      string `json:"peer,omitempty"`      // address of the other one on that link
	PeerKey   string `json:"peer_key,omitempty"`
	// TwoWay lets the administrator take over on the primary what was changed
	// on the secondary. Off, nothing ever flows from the secondary.
	TwoWay   bool   `json:"two_way,omitempty"`  // code of the other one's key, put in by hand
	Password string `json:"password,omitempty"` // of versions before 0.22.5, no longer used
	// Addresses are shared by both. Machines behind them use these as gateway.
	Addresses []SharedAddress `json:"addresses,omitempty"`
	// Preempt lets the primary take over again when it is back.
	Preempt bool `json:"preempt,omitempty"`
	// Copy names the parts of the settings the primary copies to the
	// secondary, see SyncParts.
	Copy []string `json:"copy,omitempty"`
}

type SharedAddress struct {
	Interface string `json:"interface"`
	Address   string `json:"address"` // with the size of its network, "192.168.1.1/24"
	Group     int    `json:"group"`   // VRRP router ID, the same on both
}

// PairPort is where the two talk to each other, see internal/web/hapair.go.
const PairPort = 3781

var reCode = regexp.MustCompile(`^([A-Z2-7]{4}-){7}[A-Z2-7]{4}$`)

// SyncPort carries the open connections between the two.
const SyncPort = 3780

// Shared is the address both hold on an interface, if any.
func (c *Config) Shared(iface string) (netip.Prefix, bool) {
	if !c.HA.Enabled {
		return netip.Prefix{}, false
	}
	for _, a := range c.HA.Addresses {
		if a.Interface == iface {
			p, err := netip.ParsePrefix(a.Address)
			return p, err == nil
		}
	}
	return netip.Prefix{}, false
}

// Standby is what the one that is not in charge runs: nothing that only one of
// the two may do.
func (c *Config) Standby() *Config {
	n := c.Clone()
	for i := range n.Interfaces {
		x := &n.Interfaces[i]
		if _, ok := c.Shared(x.ID); ok { // only one may give addresses or call itself the router
			x.DHCP.Enabled = false
			x.IPv6.Server, x.IPv6.RA.Mode = false, ""
		}
		if x.Mode == "pppoe" { // the provider allows one connection
			x.Disabled = true
		}
	}
	// Calls to the other side are made by one machine only: two with the same
	// keys would push each other off. Who calls in still reaches either.
	for i := range n.VPN.Sites {
		if s := &n.VPN.Sites[i]; s.Host != "" {
			s.Disabled = true
		}
	}
	for i := range n.IPsec.Tunnels {
		if t := &n.IPsec.Tunnels[i]; t.Peer != "" {
			t.Disabled = true
		}
	}
	for i := range n.OpenVPNClients {
		n.OpenVPNClients[i].Disabled = true
	}
	// Behind a shared WAN address WireGuard runs on the one in charge alone: a
	// client turns to whatever address it was last written to from, and the
	// other one would draw it away to its own.
	if slices.ContainsFunc(c.HA.Addresses, func(a SharedAddress) bool { x := c.Iface(a.Interface); return x != nil && x.Type == "wan" }) {
		n.VPN.Enabled = false
	}
	n.DDNS = nil
	n.PPPoEServer.Enabled = false
	return n
}

func (c *Config) validateHA() error {
	h := c.HA
	if !h.Enabled {
		return nil
	}
	if h.Role != "primary" && h.Role != "secondary" {
		return errors.New("high availability: choose whether this is the primary or the secondary")
	}
	link := c.Iface(h.Interface)
	if link == nil || link.Disabled || link.Type != "lan" || link.Mode != "static" {
		return errors.New("high availability: the link to the other machine must be a local interface with a static address")
	}
	own, err := netip.ParsePrefix(link.Address)
	if err != nil {
		return err
	}
	if p, err := netip.ParseAddr(h.Peer); err != nil || !own.Masked().Contains(p) || p == own.Addr() {
		return fmt.Errorf("high availability: the other machine needs an address of its own in %s", own.Masked())
	}
	if h.PeerKey != "" && !reCode.MatchString(h.PeerKey) {
		return errors.New("high availability: that is not the code of a machine")
	}
	if err := validateParts(h.Copy); err != nil {
		return err
	}
	if len(h.Addresses) == 0 {
		return errors.New("high availability: add at least one shared address")
	}
	seen, groups := []string{}, []int{}
	for _, a := range h.Addresses {
		x := c.Iface(a.Interface)
		if x == nil || x.Disabled || x.Mode != "static" || a.Interface == h.Interface {
			return fmt.Errorf("shared address %s: choose an interface with a static address, not the link between the machines", a.Address)
		}
		p, err := netip.ParsePrefix(a.Address)
		mine, err2 := netip.ParsePrefix(x.Address)
		if err != nil || err2 != nil || !p.Addr().Is4() || p.Bits() != mine.Bits() || !mine.Masked().Contains(p.Addr()) || p.Addr() == mine.Addr() {
			return fmt.Errorf("shared address %s: it must be a free address in the network of %s, written like it", a.Address, x.Name)
		}
		if slices.Contains(seen, a.Interface) {
			return fmt.Errorf("%s has two shared addresses", x.Name)
		}
		if a.Group < 1 || a.Group > 255 || slices.Contains(groups, a.Group) {
			return errors.New("every shared address needs a group number of its own, from 1 to 255")
		}
		seen, groups = append(seen, a.Interface), append(groups, a.Group)
	}
	return nil
}
