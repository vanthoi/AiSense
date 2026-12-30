package config

import (
	"fmt"
	"net/netip"
	"strings"
)

// Limit holds what one machine, or a network of machines, may use of the lines.
type Limit struct {
	ID       string  `json:"id"`
	Disabled bool    `json:"disabled,omitempty"`
	Name     string  `json:"name,omitempty"`
	Target   string  `json:"target"`         // IP | CIDR | <iface>:net | @alias
	Down     float64 `json:"down,omitempty"` // Mbit/s, 0 is not limited
	Up       float64 `json:"up,omitempty"`
	// Shared gives all addresses of the target the speed together, not each.
	Shared bool `json:"shared,omitempty"`
}

// Networks are the addresses a value stands for: an IP address, a network,
// "<iface>:net" or "@alias". ok is false when some of it cannot be told.
func (c *Config) Networks(v string) (out []netip.Prefix, ok bool) {
	ok = true
	var add func(v string, depth int)
	add = func(v string, depth int) {
		if p, err := netip.ParsePrefix(v); err == nil {
			out = append(out, p.Masked())
			return
		}
		if a, err := netip.ParseAddr(v); err == nil {
			out = append(out, netip.PrefixFrom(a, a.BitLen()))
			return
		}
		if id, is := strings.CutSuffix(v, ":net"); is {
			if i := c.Iface(id); i != nil && i.Address != "" {
				add(i.Address, depth)
				return
			}
		}
		if name, is := strings.CutPrefix(v, "@"); is && depth < 3 {
			for _, a := range c.Aliases {
				if a.Name == name && a.Type != "port" {
					for _, x := range a.Values {
						add(x, depth+1)
					}
					return
				}
			}
		}
		// A name in an alias stands for whatever it is looked up to be; the
		// engine puts the addresses in its place.
		if depth == 0 || !IsHostName(v) {
			ok = false
		}
	}
	add(v, 0)
	return out, ok
}

func (c *Config) validateLimits() error {
	seen := map[string]bool{}
	for _, l := range c.Limits {
		if !reDDNSID.MatchString(l.ID) || seen[l.ID] {
			return fmt.Errorf("limits: bad or double entry %q", l.ID)
		}
		seen[l.ID] = true
		if len(l.Name) > 100 || strings.ContainsAny(l.Name, "\r\n\"") {
			return fmt.Errorf("limits: the name %q is not usable", l.Name)
		}
		if n, ok := c.Networks(l.Target); !ok || len(n) == 0 {
			return fmt.Errorf("limits: %q is not an address, a network or an alias of addresses", l.Target)
		}
		if l.Down == 0 && l.Up == 0 {
			return fmt.Errorf("limits: enter a speed for %s", l.Target)
		}
		for _, v := range []float64{l.Down, l.Up} {
			if v != 0 && (v < 0.1 || v > maxMbit) {
				return fmt.Errorf("limits: the speed for %s must be between 0.1 and 100000 Mbit/s", l.Target)
			}
		}
	}
	return nil
}
