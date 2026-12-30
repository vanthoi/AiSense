package config

import (
	"fmt"
	"net/netip"
)

// NAT is what goes beyond the port forwards.
type NAT struct {
	// OldReflection was one switch for every entry; Normalize moves it into them.
	OldReflection bool       `json:"reflection,omitempty"`
	OneToOne      []OneToOne `json:"one_to_one,omitempty"`
	// Outbound is how connections leaving through a WAN are translated: ""
	// automatic, "hybrid" (own rules first), "manual" (own rules only), "off".
	Outbound string     `json:"outbound,omitempty"`
	Rules    []Outbound `json:"rules,omitempty"`
}

// OneToOne gives one machine inside an address of its own on a WAN, both ways.
type OneToOne struct {
	// Reflection lets the machines inside use the external address too.
	Reflection  bool   `json:"reflection,omitempty"`
	ID          string `json:"id"`
	Enabled     bool   `json:"enabled"`
	Interface   string `json:"interface"`
	External    string `json:"external"`
	Internal    string `json:"internal"`
	Description string `json:"description"`
}

// Outbound is one rule for connections leaving through a WAN.
type Outbound struct {
	ID        string `json:"id"`
	Enabled   bool   `json:"enabled"`
	Interface string `json:"interface"`
	Src       string `json:"src"`
	Dst       string `json:"dst"`
	// To is the virtual IP the connection leaves with; "" is the address of the
	// interface. NoNAT leaves the connection as it is.
	To          string `json:"to,omitempty"`
	NoNAT       bool   `json:"no_nat,omitempty"`
	Description string `json:"description"`
}

// ownAddress tells whether a is the fixed address of the interface or one of
// its virtual IPs; only virtual IPs when vip is set.
func (c *Config) ownAddress(iface string, a netip.Addr, vip bool) bool {
	if i := c.Iface(iface); !vip && i != nil && i.Mode == "static" {
		if p, err := netip.ParsePrefix(i.Address); err == nil && p.Addr() == a {
			return true
		}
	}
	for _, v := range c.VirtualIPs {
		if p, err := netip.ParsePrefix(v.Address); err == nil && v.Interface == iface && p.Addr() == a {
			return true
		}
	}
	return false
}

func (c *Config) validateNAT() error {
	n := c.NAT
	switch n.Outbound {
	case "", "hybrid", "manual", "off":
	default:
		return fmt.Errorf("outbound NAT: unknown mode %q", n.Outbound)
	}
	ids, outside, inside := map[string]bool{}, map[string]bool{}, map[string]bool{}
	wan := func(id, what, iface, description string) error {
		if !reID.MatchString(id) || ids[id] {
			return fmt.Errorf("%s: ID %q is invalid or duplicated", what, id)
		}
		ids[id] = true
		if i := c.Iface(iface); i == nil || i.Type != "wan" {
			return fmt.Errorf("%s: choose a WAN interface", what)
		}
		return plainText("description", description)
	}
	for _, o := range n.OneToOne {
		if err := wan(o.ID, "1:1 NAT", o.Interface, o.Description); err != nil {
			return err
		}
		e, err := netip.ParseAddr(o.External)
		if err != nil || !e.Is4() || !c.ownAddress(o.Interface, e, false) {
			return fmt.Errorf("1:1 NAT: %q must be a virtual IP or the fixed address of that interface", o.External)
		}
		a, err := netip.ParseAddr(o.Internal)
		if err != nil || !a.Is4() {
			return fmt.Errorf("1:1 NAT: %q must be an IPv4 address", o.Internal)
		}
		if o.Enabled && (outside[o.External] || inside[o.Internal]) {
			return fmt.Errorf("1:1 NAT: %s or %s is already mapped", o.External, o.Internal)
		}
		if o.Enabled {
			outside[o.External], inside[o.Internal] = true, true
		}
	}
	for _, o := range n.Rules {
		// A local network may be translated too: a modem or an SFP module on a
		// port of its own only answers addresses of its own network.
		if !reID.MatchString(o.ID) || ids[o.ID] {
			return fmt.Errorf("outbound NAT: ID %q is invalid or duplicated", o.ID)
		}
		ids[o.ID] = true
		if i := c.Iface(o.Interface); i == nil || i.Type == "mgmt" || i.Mode == "external" {
			return fmt.Errorf("outbound NAT: choose an interface that AiSense manages")
		}
		if err := plainText("description", o.Description); err != nil {
			return err
		}
		for _, p := range []string{o.Src, o.Dst} {
			if err := c.checkEndpoint(p); err != nil {
				return fmt.Errorf("outbound NAT: %w", err)
			}
			if p == "self" || c.families(p)&V4 == 0 {
				return fmt.Errorf("outbound NAT: %q is not an IPv4 source or destination", p)
			}
		}
		if o.To == "" {
			continue
		}
		if a, err := netip.ParseAddr(o.To); o.NoNAT || err != nil || !a.Is4() || !c.ownAddress(o.Interface, a, true) {
			return fmt.Errorf("outbound NAT: %q is not a virtual IP of that interface", o.To)
		}
	}
	return nil
}
