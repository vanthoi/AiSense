package config

import (
	"fmt"
	"net/netip"
)

// NewOverlap refuses two interfaces in one network: the machine could not tell
// which of them leads to an address. was is what runs now, and an overlap it
// already has is let through, so that an installed machine stays changeable.
func NewOverlap(was, now *Config) error {
	had := map[[2]string]bool{}
	for _, p := range was.overlaps() {
		had[p] = true
	}
	for _, p := range now.overlaps() {
		if !had[p] {
			return fmt.Errorf("interface %s: its network overlaps that of interface %s", p[1], p[0])
		}
	}
	return nil
}

func (c *Config) overlaps() (out [][2]string) {
	type net struct {
		id string
		p  netip.Prefix
	}
	var seen []net
	for _, i := range c.Interfaces {
		p, err := netip.ParsePrefix(i.Address)
		if i.Disabled || i.Mode != "static" || err != nil {
			continue
		}
		for _, o := range seen {
			if o.p.Overlaps(p) {
				out = append(out, [2]string{o.id, i.ID})
			}
		}
		seen = append(seen, net{i.ID, p})
	}
	return out
}
