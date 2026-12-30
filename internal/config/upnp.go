package config

import (
	"fmt"
	"net/netip"
	"slices"
	"strconv"
	"strings"
)

// UPnP lets programs of the LAN open ports on WAN for themselves (UPnP IGD,
// NAT-PMP and PCP), with miniupnpd.
type UPnP struct {
	IGD        bool     `json:"igd,omitempty"` // UPnP IGD
	PCP        bool     `json:"pcp,omitempty"` // NAT-PMP and PCP
	WAN        string   `json:"wan,omitempty"` // "" is the first WAN
	Interfaces []string `json:"interfaces,omitempty"`
	// Rules are "allow|deny outside-ports address inside-ports", first match.
	Rules       []string `json:"rules,omitempty"`
	DefaultDeny bool     `json:"default_deny,omitempty"` // only what a rule allows
	// Others lets a machine open ports for another one, which some old
	// programs need. Off is safer.
	Others bool `json:"others,omitempty"`
}

func (u UPnP) Enabled() bool { return u.IGD || u.PCP }

// UPnPWAN is the interface the ports are opened on, nil when there is none.
func (c *Config) UPnPWAN() *Interface {
	if c.UPnP.WAN != "" {
		return c.Iface(c.UPnP.WAN)
	}
	for i := range c.Interfaces {
		if x := &c.Interfaces[i]; x.Type == "wan" && !x.Disabled {
			return x
		}
	}
	return nil
}

func portRange(s string) bool {
	a, b, two := strings.Cut(s, "-")
	x, err := strconv.ParseUint(a, 10, 16)
	if !two {
		return err == nil && x > 0
	}
	y, err2 := strconv.ParseUint(b, 10, 16)
	return err == nil && err2 == nil && x <= y
}

func (c *Config) validateUPnP() error {
	u := c.UPnP
	if !u.Enabled() {
		return nil
	}
	if w := c.UPnPWAN(); w == nil || w.Type != "wan" || w.Disabled {
		return fmt.Errorf("UPnP: choose a WAN interface that is switched on")
	}
	if len(u.Interfaces) == 0 {
		return fmt.Errorf("UPnP: choose at least one LAN interface")
	}
	for n, id := range u.Interfaces {
		i := c.Iface(id)
		if i == nil || i.Type != "lan" || i.Disabled || slices.Contains(u.Interfaces[:n], id) {
			return fmt.Errorf("UPnP: choose a LAN interface that is switched on")
		}
	}
	if len(u.Rules) > 100 {
		return fmt.Errorf("UPnP: at most 100 rules")
	}
	for _, r := range u.Rules {
		f := strings.Fields(r)
		ok := len(f) == 4 && (f[0] == "allow" || f[0] == "deny") && portRange(f[1]) && portRange(f[3])
		if ok {
			p, err := netip.ParsePrefix(f[2])
			ok = err == nil && p.Addr().Is4()
		}
		if !ok {
			return fmt.Errorf("UPnP: %q is not a rule like \"allow 1024-65535 192.168.1.0/24 1024-65535\"", r)
		}
	}
	return nil
}
