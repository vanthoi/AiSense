package config

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"strings"
)

// PortalPort serves the sign-in page of the captive portal.
const PortalPort = 8002

// Portal holds back the devices of some local networks until they sign in on a
// page of the firewall, as pfSense's Captive Portal does.
type Portal struct {
	Enabled    bool     `json:"enabled,omitempty"`
	Interfaces []string `json:"interfaces,omitempty"`
	Title      string   `json:"title,omitempty"`
	Terms      string   `json:"terms,omitempty"`
	Accept     bool     `json:"accept,omitempty"`   // accepting the terms is enough
	Accounts   bool     `json:"accounts,omitempty"` // a user name and password
	Vouchers   bool     `json:"vouchers,omitempty"` // a code handed out
	Hours      int      `json:"hours,omitempty"`    // how long a sign-in lasts
	AllowMACs  []string `json:"allow_macs,omitempty"`
	AllowTo    []string `json:"allow_to,omitempty"` // IPv4 addresses and networks open to everyone
	Custom     bool     `json:"custom,omitempty"`   // show HTML in place of the built-in page
	HTML       string   `json:"html,omitempty"`     // with {{title}}, {{terms}}, {{message}} and {{forms}}
}

// Lasts is the hours a sign-in holds.
func (p Portal) Lasts() int {
	if p.Hours == 0 {
		return 8
	}
	return p.Hours
}

// PortalInterfaces are the networks held back now.
func (c *Config) PortalInterfaces() (l []Interface) {
	if !c.Portal.Enabled {
		return nil
	}
	for _, i := range c.Interfaces {
		if !i.Disabled && slices.Contains(c.Portal.Interfaces, i.ID) {
			l = append(l, i)
		}
	}
	return l
}

func (c *Config) validatePortal() error {
	p := c.Portal
	bad := func(format string, a ...any) error { return fmt.Errorf("captive portal: "+format, a...) }
	if p.Hours < 0 || p.Hours > 24*30 {
		return bad("a sign-in lasts 1 to 720 hours")
	}
	if len(p.Title) > 100 || len(p.Terms) > 4000 {
		return bad("the title or the terms are too long")
	}
	if len(p.AllowMACs) > 200 || len(p.AllowTo) > 100 {
		return bad("too many devices or addresses let through")
	}
	if len(p.HTML) > 200<<10 {
		return bad("the page may hold 200 KB at most, pictures included")
	}
	if p.Custom && !strings.Contains(p.HTML, "{{forms}}") {
		return bad("the page needs {{forms}}, where people sign in")
	}
	for _, m := range p.AllowMACs {
		if h, err := net.ParseMAC(m); err != nil || len(h) != 6 || h.String() != m {
			return bad("%q is not a hardware address like 00:11:22:33:44:55", m)
		}
	}
	for _, a := range p.AllowTo {
		if x, err := netip.ParseAddr(a); err == nil && x.Is4() {
			continue
		}
		if x, err := netip.ParsePrefix(a); err != nil || !x.Addr().Is4() || x.Bits() == 0 || strings.Contains(a, " ") {
			return bad("%q is not an IPv4 address or network", a)
		}
	}
	if !p.Enabled {
		return nil
	}
	if len(p.Interfaces) == 0 {
		return bad("choose the network to hold back")
	}
	for _, id := range p.Interfaces {
		k := slices.IndexFunc(c.Interfaces, func(i Interface) bool { return i.ID == id })
		if k < 0 {
			return bad("unknown interface %q", id)
		}
		if c.Interfaces[k].Type != "lan" || c.Interfaces[k].Mode != "static" {
			return bad("%s is not a local network with a fixed address", c.Interfaces[k].Name)
		}
	}
	if !p.Accept && !p.Accounts && !p.Vouchers {
		return bad("choose at least one way to sign in")
	}
	if c.Web.Port == PortalPort {
		return errors.New("captive portal: it uses port 8002, choose another port for the admin page")
	}
	return nil
}
