package config

import (
	"fmt"
	"net/netip"
	"slices"
)

// IGMP passes multicast, such as IPTV of a provider, from WAN to the LANs, with
// igmpproxy.
type IGMP struct {
	Enabled    bool     `json:"enabled,omitempty"`
	Upstream   string   `json:"upstream,omitempty"` // where the streams come from
	Downstream []string `json:"downstream,omitempty"`
	// Sources are the networks the streams are sent from, when they are not on
	// the network of the upstream interface itself.
	Sources []string `json:"sources,omitempty"`
}

func (c *Config) validateIGMP() error {
	m := c.IGMP
	if !m.Enabled {
		return nil
	}
	up := c.Iface(m.Upstream)
	if up == nil || up.Disabled {
		return fmt.Errorf("IGMP proxy: choose the interface the streams come in on")
	}
	if len(m.Downstream) == 0 {
		return fmt.Errorf("IGMP proxy: choose at least one interface to send the streams to")
	}
	for n, id := range m.Downstream {
		i := c.Iface(id)
		if i == nil || i.Type != "lan" || i.Disabled || id == m.Upstream || slices.Contains(m.Downstream[:n], id) {
			return fmt.Errorf("IGMP proxy: choose a LAN interface that is switched on")
		}
	}
	if len(m.Sources) > 50 {
		return fmt.Errorf("IGMP proxy: at most 50 source networks")
	}
	for _, s := range m.Sources {
		if p, err := netip.ParsePrefix(s); err != nil || !p.Addr().Is4() {
			return fmt.Errorf("IGMP proxy: %q is not an IPv4 network like 10.0.0.0/8", s)
		}
	}
	return nil
}
