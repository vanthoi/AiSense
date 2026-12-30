package config

import (
	"fmt"
	"net/netip"
	"slices"
)

// PPPoERules is the interface ID of the rules for those who dial in with PPPoE.
const PPPoERules = "pppoesrv"

// PPPoEDevices matches the devices of their connections.
const PPPoEDevices = "pppoes*"

// PPPoEServer lets devices on one card dial in, as with an Internet provider.
type PPPoEServer struct {
	Enabled   bool   `json:"enabled,omitempty"`
	Interface string `json:"interface,omitempty"`
	// Address is this firewall's, with the network the clients are given
	// addresses from, such as 10.64.0.1/24.
	Address string   `json:"address,omitempty"`
	Auth    []string `json:"auth,omitempty"` // "mschap2", "chap", "pap"
	// Accounts is "" for AiSense's own users, or an authentication server.
	Accounts string   `json:"accounts,omitempty"`
	DNS      []string `json:"dns,omitempty"` // empty: this firewall
	Service  string   `json:"service,omitempty"`
	Max      int      `json:"max,omitempty"` // connections at once
	// Closed keeps clients off the Internet unless a rule lets them.
	Closed bool `json:"closed,omitempty"`
}

var pppAuth = []string{"mschap2", "chap", "pap"}

// Methods are the allowed ways to sign in, the preferred first.
func (s PPPoEServer) Methods() (l []string) {
	for _, m := range pppAuth {
		if slices.Contains(s.Auth, m) {
			l = append(l, m)
		}
	}
	return l
}

// Sessions is how many may be connected at once.
func (s PPPoEServer) Sessions() int {
	if s.Max > 0 {
		return s.Max
	}
	return 32
}

// AuthServer is the server with that ID.
func (c *Config) AuthServer(id string) *AuthServer {
	for i := range c.AuthServers {
		if c.AuthServers[i].ID == id {
			return &c.AuthServers[i]
		}
	}
	return nil
}

func (c *Config) validatePPPoEServer() error {
	s := c.PPPoEServer
	bad := func(f string, a ...any) error { return fmt.Errorf("PPPoE Server: "+f, a...) }
	if s.Max < 0 || s.Max > 250 {
		return bad("between 1 and 250 connections at once")
	}
	if len(s.Service) > 64 || plainText("service name", s.Service) != nil {
		return bad("the service name is too long or contains control characters")
	}
	for _, m := range s.Auth {
		if !slices.Contains(pppAuth, m) {
			return bad("unknown way to sign in %q", m)
		}
	}
	if len(s.DNS) > 2 {
		return bad("at most two DNS servers")
	}
	for _, d := range s.DNS {
		if a, err := netip.ParseAddr(d); err != nil || !a.Is4() {
			return bad("%q is not an IPv4 address", d)
		}
	}
	if !s.Enabled {
		return nil
	}
	i := c.Iface(s.Interface)
	if i == nil {
		return bad("choose the card devices dial in on")
	}
	if i.Type != "lan" || i.Disabled {
		return bad("%s: choose a local network card that is turned on", i.Name)
	}
	if len(s.Methods()) == 0 {
		return bad("choose at least one way to sign in")
	}
	if s.Accounts != "" {
		x := c.AuthServer(s.Accounts)
		switch {
		case x == nil || x.Disabled:
			return bad("the chosen authentication server does not exist or is turned off")
		case x.Kind != "radius" && !slices.Equal(s.Methods(), []string{"pap"}):
			return bad("%s can only check PAP: untick the other ways to sign in, or choose a RADIUS server", x.Name)
		}
	}
	p, err := netip.ParsePrefix(s.Address)
	if err != nil || !p.Addr().Is4() || !p.Addr().IsPrivate() || p.Bits() < 16 || p.Bits() > 30 || p.Addr() == p.Masked().Addr() {
		return bad("enter a private address with its network, like 10.64.0.1/24")
	}
	for _, o := range c.Interfaces {
		if q, err := netip.ParsePrefix(o.Address); err == nil && q.Masked().Overlaps(p.Masked()) {
			return bad("the network %s is already used by %s", p.Masked(), o.Name)
		}
	}
	for name, a := range map[string]string{"WireGuard": c.VPN.Address, "OpenVPN": c.OpenVPN.Address} {
		if q, err := netip.ParsePrefix(a); err == nil && q.Masked().Overlaps(p.Masked()) {
			return bad("the network %s is already used by %s", p.Masked(), name)
		}
	}
	return nil
}
