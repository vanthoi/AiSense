package engine

import (
	"fmt"
	"net/netip"

	"aisense/internal/config"
)

// freeAddresses refuses a new address of an interface that would take away
// reachability: a network that another interface has, or an address that a
// device there already holds.
func (e *Engine) freeAddresses(next, old *config.Config) error {
	for _, i := range next.Interfaces {
		p, err := netip.ParsePrefix(i.Address)
		if err != nil || i.Disabled || i.Mode != "static" || !p.Addr().Is4() {
			continue
		}
		if was := old.Iface(i.ID); was != nil && !was.Disabled && was.Address == i.Address {
			continue
		}
		for _, o := range next.Interfaces {
			if o.ID == i.ID || o.Disabled || i.Type == "wan" && o.Type == "wan" {
				continue
			}
			var theirs []netip.Prefix
			if q, err := netip.ParsePrefix(o.Address); err == nil && o.Mode == "static" {
				theirs = []netip.Prefix{q}
			} else if o.Mode != "static" && e.res != nil {
				theirs = e.res(o.L3())
			}
			for _, q := range theirs {
				if q.Addr().Is4() && p.Overlaps(q) {
					return fmt.Errorf("%s cannot use the network %s: %s already uses it", i.Name, p.Masked(), o.Name)
				}
			}
		}
		if e.Holder != nil {
			if mac := e.Holder(i.L3(), p.Addr()); mac != "" {
				return fmt.Errorf("%s cannot use the address %s: the device %s already has it", i.Name, p.Addr(), mac)
			}
		}
	}
	return nil
}
