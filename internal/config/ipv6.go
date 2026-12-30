package config

import (
	"errors"
	"fmt"
	"net/netip"
	"regexp"
	"slices"
)

// IPv6 is the second address family of an interface. A zero value is off, so
// configurations from before it existed do not change.
type IPv6 struct {
	Mode    string `json:"mode,omitempty"`    // "" off | static | slaac, dhcp (WAN) | track (LAN: part of the prefix WAN was given)
	Address string `json:"address,omitempty"` // static, with prefix length
	Gateway string `json:"gateway,omitempty"` // static WAN
	// PrefixSize is what WAN asks the provider for: 48 to 64, 0 is 56. The
	// provider decides what it gives.
	PrefixSize int    `json:"prefix_size,omitempty"`
	PrefixOnly bool   `json:"prefix_only,omitempty"` // no address for WAN itself
	NoHint     bool   `json:"no_hint,omitempty"`     // do not say which size is wanted
	WaitRA     bool   `json:"wait_ra,omitempty"`     // ask only after the router in front has announced itself
	NAT        bool   `json:"nat,omitempty"`         // hide the LANs behind WAN's address, when there is no prefix
	Subnet     string `json:"subnet,omitempty"`      // track: hexadecimal number of the part to use; empty is automatic
	From       string `json:"from,omitempty"`        // LAN: ID of the WAN whose addresses it has; empty is "wan"
	RA         RA     `json:"ra,omitzero"`
	// The DHCPv6 server. Start and End are the last part of an address, like ::1000.
	Server bool   `json:"server,omitempty"`
	Start  string `json:"start,omitempty"`
	End    string `json:"end,omitempty"`
	Lease  string `json:"lease,omitempty"`
	// Give is how 0.10.0 stored RA and Server together; Normalize converts it.
	Give string `json:"give,omitempty"`
}

// RA is what the router advertisements on a LAN tell its machines. Zero values
// are automatic. The modes and their names are those of pfSense.
type RA struct {
	Mode     string   `json:"mode,omitempty"`     // "" off | router | unmanaged | stateless | managed | assisted
	Priority string   `json:"priority,omitempty"` // "" normal | low | high
	Interval int      `json:"interval,omitempty"` // seconds between two of them; 0 is 600
	Lifetime int      `json:"lifetime,omitempty"` // seconds machines keep this router; 0 is three intervals
	DNS      []string `json:"dns,omitempty"`      // empty: this firewall
}

// FromServer reports whether machines are told to ask a DHCPv6 server for an address.
func (r RA) FromServer() bool { return r.Mode == "managed" || r.Mode == "assisted" }

func (r RA) EffectiveInterval() int {
	if r.Interval == 0 {
		return 600
	}
	return r.Interval
}

func (r RA) EffectiveLifetime() int {
	if r.Lifetime == 0 {
		return min(3*r.EffectiveInterval(), 9000)
	}
	return r.Lifetime
}

func (r RA) validate() error {
	switch r.Mode {
	case "", "router", "unmanaged", "stateless", "managed", "assisted":
	default:
		return fmt.Errorf("router advertisement: invalid mode %q", r.Mode)
	}
	if r.Priority != "" && r.Priority != "low" && r.Priority != "high" {
		return fmt.Errorf("router advertisement: invalid priority %q", r.Priority)
	}
	if r.Interval != 0 && (r.Interval < 4 || r.Interval > 1800) {
		return fmt.Errorf("router advertisement: the interval must be between 4 and 1800 seconds, not %d", r.Interval)
	}
	if r.Lifetime != 0 && (r.Lifetime < r.EffectiveInterval() || r.Lifetime > 9000) {
		return fmt.Errorf("router advertisement: the router lifetime must be between the interval (%d) and 9000 seconds, not %d", r.EffectiveInterval(), r.Lifetime)
	}
	if len(r.DNS) > 3 {
		return errors.New("router advertisement: at most 3 DNS servers")
	}
	for _, d := range r.DNS {
		if a, err := netip.ParseAddr(d); err != nil || !a.Is6() || a.Is4In6() || a.Zone() != "" || a.IsMulticast() || a.IsUnspecified() || a.IsLoopback() || a.IsLinkLocalUnicast() {
			return fmt.Errorf("router advertisement: %q is not an IPv6 address of a DNS server", d)
		}
	}
	return nil
}

func (v *IPv6) convert() {
	switch v.Give {
	case "slaac":
		v.RA.Mode, v.Server = "stateless", false
	case "both":
		v.RA.Mode, v.Server = "assisted", true
	case "dhcp":
		v.RA.Mode, v.Server = "managed", true
	default:
		return // unknown ones are refused by Validate
	}
	v.Give = ""
}

// Relay passes DHCP requests on to a server in another network.
type Relay struct {
	Enabled    bool     `json:"enabled,omitempty"`
	Interfaces []string `json:"interfaces,omitempty"` // where the clients are
	Servers    []string `json:"servers,omitempty"`
	AgentID    bool     `json:"agent_id,omitempty"` // tell the server which LAN and which firewall a request is from
}

var reSubnet = regexp.MustCompile(`^[0-9a-f]{1,4}$`)

func (v IPv6) EffectivePrefixSize() int {
	if v.PrefixSize == 0 {
		return 56
	}
	return v.PrefixSize
}

// Announces reports whether machines on this LAN are sent router advertisements.
func (n Interface) Announces() bool { return !n.Disabled && n.IPv6.Mode != "" && n.IPv6.RA.Mode != "" }

func (r Relay) On(id string) bool { return r.Enabled && slices.Contains(r.Interfaces, id) }

// host64 parses the last half of an address.
func host64(s string) (uint64, bool) {
	a, err := netip.ParseAddr(s)
	if err != nil || !a.Is6() || a.Zone() != "" || a.Is4In6() {
		return 0, false
	}
	b := a.As16()
	var hi, lo uint64
	for i := range 8 {
		hi, lo = hi<<8|uint64(b[i]), lo<<8|uint64(b[i+8])
	}
	return lo, hi == 0 && lo != 0
}

func (n *Interface) validateIPv6() error {
	v := n.IPv6
	if v.Mode == "" {
		return nil
	}
	if n.Mode == "external" {
		return errors.New("IPv6 can only be set up on a card AiSense manages")
	}
	if m := n.L3MTU(); m < 1280 {
		return fmt.Errorf("IPv6 needs an MTU of at least 1280, not %d", m)
	}
	wan := n.Type == "wan"
	switch v.Mode {
	case "slaac", "dhcp":
		if n.Type == "lan" {
			return errors.New("a LAN needs a static IPv6 address or a part of the prefix of WAN")
		}
	case "track":
		if n.Type != "lan" {
			return errors.New("only a LAN can use a part of the prefix of WAN")
		}
		if v.Subnet != "" && !reSubnet.MatchString(v.Subnet) {
			return fmt.Errorf("IPv6: the subnet number %q must be hexadecimal, from 0 to ffff", v.Subnet)
		}
	case "static":
		p, err := netip.ParsePrefix(v.Address)
		if err != nil || !p.Addr().Is6() || p.Addr().Is4In6() || p.Addr().IsLinkLocalUnicast() || p.Addr().IsMulticast() || p.Addr().IsLoopback() || p.Addr().IsUnspecified() || p.Bits() < 16 {
			return fmt.Errorf("static IPv6 address %q must look like 2001:db8:1::1/64", v.Address)
		}
		if n.Type == "lan" && p.Bits() != 64 && v.RA.Mode != "" {
			return errors.New("IPv6: machines can only be given addresses in a /64 network")
		}
		if n.Type == "lan" && p.Addr() == p.Masked().Addr() {
			return fmt.Errorf("IPv6: %s is the name of the network, use an address in it such as %s", p.Addr(), p.Addr().Next())
		}
	default:
		return fmt.Errorf("invalid IPv6 mode %q", v.Mode)
	}
	if v.Gateway != "" {
		if a, err := netip.ParseAddr(v.Gateway); err != nil || !a.Is6() || a.Zone() != "" || a.Is4In6() || !wan || v.Mode != "static" {
			return fmt.Errorf("invalid IPv6 gateway %q", v.Gateway)
		}
	}
	if v.PrefixSize != 0 && (v.PrefixSize < 48 || v.PrefixSize > 64) {
		return fmt.Errorf("IPv6: the prefix size %d must be between 48 and 64", v.PrefixSize)
	}
	if v.NAT && !wan {
		return errors.New("IPv6: the address can only be shared on WAN")
	}
	if v.Give != "" {
		return fmt.Errorf("invalid IPv6 service %q", v.Give)
	}
	if err := v.RA.validate(); err != nil {
		return err
	}
	if v.RA.Mode == "" && !v.Server {
		return nil
	}
	if n.Type != "lan" {
		return errors.New("IPv6 addresses can only be given out on a LAN")
	}
	if v.Server {
		s, ok1 := host64(v.Start)
		e, ok2 := host64(v.End)
		if !ok1 || !ok2 || e < s {
			return fmt.Errorf("the DHCPv6 range %s–%s must be two endings such as ::1000 and ::1fff", v.Start, v.End)
		}
		if !v.RA.FromServer() {
			return errors.New("machines only ask the DHCPv6 server when Router Advertisement is set to Managed or Assisted")
		}
	}
	if v.Lease != "" && !reLease.MatchString(v.Lease) {
		return fmt.Errorf("invalid lease time %q (for example 12h or 30m)", v.Lease)
	}
	return nil
}

func (c *Config) validateNetworks6() error {
	for k, i := range c.Interfaces {
		p, err := netip.ParsePrefix(i.IPv6.Address)
		if err != nil || i.IPv6.Mode != "static" {
			continue
		}
		for _, o := range c.Interfaces[k+1:] {
			if q, err := netip.ParsePrefix(o.IPv6.Address); err == nil && o.IPv6.Mode == "static" && p.Overlaps(q) {
				return fmt.Errorf("IPv6: %s and %s use the same network", i.Name, o.Name)
			}
		}
	}
	seen := map[string]bool{}
	for _, i := range c.Interfaces {
		if i.IPv6.Mode != "track" {
			continue
		}
		w := c.Uplink(i)
		if w.IPv6.Mode != "dhcp" {
			return fmt.Errorf("IPv6 of %s follows the prefix of %s, so %s must use DHCPv6", i.Name, w.Name, w.Name)
		}
		if i.IPv6.Subnet == "" {
			continue
		}
		var id uint
		fmt.Sscanf(i.IPv6.Subnet, "%x", &id)
		if size := w.IPv6.EffectivePrefixSize(); id >= 1<<(64-size) {
			return fmt.Errorf("IPv6: subnet number %s of %s does not fit into a /%d prefix", i.IPv6.Subnet, i.Name, size)
		}
		if n := fmt.Sprint(w.ID, id); seen[n] {
			return fmt.Errorf("IPv6: two interfaces use subnet number %s", i.IPv6.Subnet)
		} else {
			seen[n] = true
		}
	}
	return nil
}

func (c *Config) validateRelays() error {
	for _, i := range c.Interfaces {
		if v := i.IPv6; v.Mode != "" && v.RA.FromServer() && !v.Server && !c.Relay6.On(i.ID) {
			return fmt.Errorf("Router Advertisement of %s sends machines to a DHCPv6 server, but there is none: turn on the DHCPv6 server or relay, or choose Unmanaged or Stateless", i.Name)
		}
	}
	for _, x := range []struct {
		r    Relay
		v6   bool
		name string
	}{{c.Relay, false, "DHCP relay"}, {c.Relay6, true, "DHCPv6 relay"}} {
		for _, s := range x.r.Servers {
			a, err := netip.ParseAddr(s)
			if err != nil || a.Is4() == x.v6 || a.Zone() != "" || a.Is4In6() || a.IsMulticast() || a.IsUnspecified() || a.IsLoopback() || a.IsLinkLocalUnicast() {
				return fmt.Errorf("%s: %q cannot be used as a server address", x.name, s)
			}
		}
		for _, id := range x.r.Interfaces {
			i := c.Iface(id)
			if i == nil || i.Type != "lan" {
				return fmt.Errorf("%s: %q is not a LAN", x.name, id)
			}
			if !x.r.Enabled {
				continue
			}
			// The address tells the server which network the request is from.
			if !x.v6 && i.Mode != "static" {
				return fmt.Errorf("%s: %s needs a static address", x.name, i.Name)
			}
			if x.v6 && i.IPv6.Mode == "" {
				return fmt.Errorf("%s: %s has no IPv6 address, set one up on its interface page first", x.name, i.Name)
			}
			// systemd-networkd always lets machines make their own address from a prefix that can change.
			if x.v6 && i.IPv6.Mode == "track" && i.IPv6.RA.Mode == "managed" {
				return fmt.Errorf("%s: %s follows the prefix of WAN, so set its Router Advertisement to Assisted instead of Managed", x.name, i.Name)
			}
			if !x.v6 && i.DHCP.Enabled || x.v6 && i.IPv6.Server {
				return fmt.Errorf("%s: AiSense itself gives out addresses on %s, turn that off first", x.name, i.Name)
			}
			for _, s := range x.r.Servers {
				a, _ := netip.ParseAddr(s)
				own := i.Address
				if x.v6 {
					own = i.IPv6.Address
				}
				if p, err := netip.ParsePrefix(own); err == nil && p.Contains(a) {
					return fmt.Errorf("%s: the server %s is in the network of %s itself, where no relay is needed", x.name, s, i.Name)
				}
			}
		}
		if x.r.Enabled && (len(x.r.Servers) == 0 || len(x.r.Interfaces) == 0) {
			return fmt.Errorf("%s: choose at least one LAN and one server", x.name)
		}
	}
	return nil
}
