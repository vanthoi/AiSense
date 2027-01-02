package config

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"regexp"
	"strings"
)

// Limited holds machines that reach only chosen places of the Internet,
// whatever the rules would let through.
type Limited struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
	// Machines by hardware address, which covers IPv4 and IPv6, or by address
	// or network.
	Machines []string `json:"machines"`
	// Allow holds addresses, networks and names; a name covers what is below it.
	Allow []string `json:"allow,omitempty"`
	Ports string   `json:"ports,omitempty"` // of those places; "" is all
	Watch bool     `json:"watch,omitempty"` // only record what would be stopped
}

var reLimitedID = regexp.MustCompile(`^[A-Za-z0-9]{1,16}$`)

// Machine reads one entry of Machines: a hardware address or a network.
func Machine(v string) (mac string, net_ netip.Prefix, ok bool) {
	if reMAC.MatchString(v) {
		if m, err := net.ParseMAC(v); err == nil && len(m) == 6 {
			return m.String(), netip.Prefix{}, true
		}
		return "", netip.Prefix{}, false
	}
	p, ok := AllowedAddress(v)
	return "", p, ok
}

// AllowedAddress reads an address or a network.
func AllowedAddress(v string) (netip.Prefix, bool) {
	if p, err := netip.ParsePrefix(v); err == nil {
		return p.Masked(), p.Bits() > 0
	}
	a, err := netip.ParseAddr(v)
	if err != nil || a.Zone() != "" {
		return netip.Prefix{}, false
	}
	return netip.PrefixFrom(a, a.BitLen()), true
}

func (c *Config) validateLimited() error {
	seen := map[string]bool{}
	for _, l := range c.Limited {
		if !reLimitedID.MatchString(l.ID) || seen[l.ID] {
			return errors.New("limited machines: an entry has no valid or no unique ID")
		}
		seen[l.ID] = true
		if strings.TrimSpace(l.Name) == "" || len(l.Name) > 60 {
			return errors.New("limited machines: give every entry a name of up to 60 characters")
		}
		if len(l.Machines) == 0 || len(l.Machines) > 500 || len(l.Allow) > 1000 {
			return fmt.Errorf("limited machines %q: name 1 to 500 machines and up to 1000 places", l.Name)
		}
		for _, m := range l.Machines {
			if _, _, ok := Machine(m); !ok {
				return fmt.Errorf("limited machines %q: %q is not a MAC address, IP address or network", l.Name, m)
			}
		}
		for _, v := range l.Allow {
			if _, ok := AllowedAddress(v); !ok && !IsHostName(v) {
				return fmt.Errorf("limited machines %q: %q is not an address, network or domain name", l.Name, v)
			}
		}
		if l.Ports != "" {
			if err := c.checkPorts(l.Ports); err != nil {
				return fmt.Errorf("limited machines %q: %w", l.Name, err)
			}
		}
	}
	return nil
}
