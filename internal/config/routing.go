package config

import (
	"errors"
	"fmt"
	"net/netip"
	"regexp"
	"slices"
	"strings"
)

// Several ways to the Internet. With a single WAN nothing here has any effect
// on the system, except static routes.

// Routing decides which WAN traffic takes.
type Routing struct {
	// Default is the way for everything no rule decides: "" is the first WAN
	// that works, in their order; else the ID of one WAN or of a group.
	Default string         `json:"default,omitempty"`
	Sticky  bool           `json:"sticky,omitempty"` // with shared load, each machine keeps to one WAN
	Groups  []GatewayGroup `json:"groups,omitempty"`
	Static  []StaticRoute  `json:"static,omitempty"`
}

// GatewayGroup joins WANs: those of the lowest tier that work share the load,
// the next tier takes over when none of them does.
type GatewayGroup struct {
	ID          string        `json:"id"` // gw1, gw2...
	Name        string        `json:"name"`
	Members     []GroupMember `json:"members"`
	Description string        `json:"description,omitempty"`
}

type GroupMember struct {
	WAN    string `json:"wan"`
	Tier   int    `json:"tier"`             // 1 to 5
	Weight int    `json:"weight,omitempty"` // share of the load within the tier; 0 is 1
}

// StaticRoute leads to a network behind another router.
type StaticRoute struct {
	ID          string `json:"id"`
	Disabled    bool   `json:"disabled,omitempty"`
	Network     string `json:"network"`
	Via         string `json:"via"` // address of the router, or the ID of a WAN
	Description string `json:"description,omitempty"`
}

// Health says how to tell whether a WAN works. Zero values are automatic.
type Health struct {
	Monitor   []string `json:"monitor,omitempty"`    // addresses to ping; one answer is enough
	Off       bool     `json:"off,omitempty"`        // do not ping, only watch cable and address
	ForceDown bool     `json:"force_down,omitempty"` // treat as not working
	Down      int      `json:"down,omitempty"`       // seconds without any answer; 0 is 6
	Loss      int      `json:"loss,omitempty"`       // percent of lost pings that count as not working; 0 is never
	Delay     int      `json:"delay,omitempty"`      // milliseconds that count as not working; 0 is never
}

func (h Health) EffectiveDown() int {
	if h.Down == 0 {
		return 6
	}
	return h.Down
}

const (
	maxWANs   = 9
	MaxGroups = 60
)

var (
	reWAN     = regexp.MustCompile(`^wan[2-9]$`)
	reGateway = regexp.MustCompile(`^gw([1-9]|[1-5][0-9]|60)$`)
)

// WANNumber is 1 for "wan", 2 for "wan2" and so on, or 0.
func WANNumber(id string) int {
	if id == "wan" {
		return 1
	}
	if reWAN.MatchString(id) {
		return int(id[3] - '0')
	}
	return 0
}

// PPPName is the network device of a PPPoE connection on that WAN.
func PPPName(id string) string {
	if n := WANNumber(id); n > 1 {
		return fmt.Sprintf("pppoe%d", n)
	}
	return PPPDevice
}

// PPPNames lists all of them.
func PPPNames() []string {
	l := []string{PPPDevice}
	for n := 2; n <= maxWANs; n++ {
		l = append(l, PPPName(fmt.Sprintf("wan%d", n)))
	}
	return l
}

// Metric keeps the default routes of several WANs apart. That of the first
// WAN stays as systemd or the kernel chooses it, which is always lower.
func (n Interface) Metric() int {
	if k := WANNumber(n.ID); k > 1 && n.Type == "wan" {
		return 1000 + 1000*k
	}
	return 0
}

// WANs returns the interfaces to the Internet in their order, those that are
// turned off as well.
func (c *Config) WANs() []Interface {
	var l []Interface
	for _, i := range c.Interfaces {
		if i.Type == "wan" {
			l = append(l, i)
		}
	}
	slices.SortStableFunc(l, func(a, b Interface) int { return WANNumber(a.ID) - WANNumber(b.ID) })
	return l
}

// MultiWAN reports whether there is anything to choose between.
func (c *Config) MultiWAN() bool { return len(c.WANs()) > 1 }

func (c *Config) GatewayGroup(id string) *GatewayGroup {
	if k := slices.IndexFunc(c.Routing.Groups, func(g GatewayGroup) bool { return g.ID == id }); k >= 0 {
		return &c.Routing.Groups[k]
	}
	return nil
}

// Uplink is the WAN whose IPv6 prefix a LAN belongs to.
func (c *Config) Uplink(n Interface) *Interface {
	if i := c.Iface(n.IPv6.From); i != nil && i.Type == "wan" {
		return i
	}
	return c.Iface("wan")
}

func (c *Config) isWAN(id string) bool { i := c.Iface(id); return i != nil && i.Type == "wan" }

func (c *Config) checkGateway(id string) error {
	if id == "" || c.isWAN(id) || c.GatewayGroup(id) != nil {
		return nil
	}
	return fmt.Errorf("there is no WAN or gateway group %q", id)
}

func (h Health) validate() error {
	if len(h.Monitor) > 4 {
		return errors.New("at most 4 addresses to monitor")
	}
	for _, m := range h.Monitor {
		if a, err := netip.ParseAddr(m); err != nil || a.Zone() != "" || a.Is4In6() || a.IsMulticast() || a.IsUnspecified() || a.IsLoopback() || a.IsLinkLocalUnicast() {
			return fmt.Errorf("%q cannot be used as an address to monitor", m)
		}
	}
	if h.Down != 0 && (h.Down < 2 || h.Down > 600) {
		return fmt.Errorf("the time without an answer must be between 2 and 600 seconds, not %d", h.Down)
	}
	if h.Loss != 0 && (h.Loss < 1 || h.Loss > 99) {
		return fmt.Errorf("the packet loss must be between 1 and 99 percent, not %d", h.Loss)
	}
	if h.Delay != 0 && (h.Delay < 5 || h.Delay > 10000) {
		return fmt.Errorf("the delay must be between 5 and 10000 ms, not %d", h.Delay)
	}
	return nil
}

func (c *Config) validateRouting() error {
	for _, i := range c.Interfaces {
		if i.Type == "wan" && WANNumber(i.ID) == 0 {
			return fmt.Errorf("a WAN cannot have the ID %q", i.ID)
		}
		if i.Type != "wan" && WANNumber(i.ID) != 0 {
			return fmt.Errorf("the ID %q is kept for a WAN", i.ID)
		}
		if err := i.Health.validate(); err != nil {
			return fmt.Errorf("interface %s: %w", i.Name, err)
		}
		if f := i.IPv6.From; f != "" && !c.isWAN(f) {
			return fmt.Errorf("interface %s: there is no WAN %q to take IPv6 from", i.Name, f)
		}
	}
	r := c.Routing
	ids, names := map[string]bool{}, map[string]bool{}
	for _, g := range r.Groups {
		if !reGateway.MatchString(g.ID) || ids[g.ID] {
			return fmt.Errorf("gateway group ID %q is invalid or duplicated", g.ID)
		}
		ids[g.ID] = true
		if n := strings.ToLower(strings.TrimSpace(g.Name)); n == "" || names[n] {
			return errors.New("every gateway group needs a name of its own")
		} else {
			names[n] = true
		}
		if err := errors.Join(plainText("name", g.Name), plainText("description", g.Description)); err != nil {
			return err
		}
		if len(g.Members) == 0 {
			return fmt.Errorf("gateway group %s: choose at least one WAN", g.Name)
		}
		seen := map[string]bool{}
		for _, m := range g.Members {
			if !c.isWAN(m.WAN) || seen[m.WAN] {
				return fmt.Errorf("gateway group %s: WAN %q does not exist or is there twice", g.Name, m.WAN)
			}
			seen[m.WAN] = true
			if m.Tier < 1 || m.Tier > 5 {
				return fmt.Errorf("gateway group %s: the tier must be between 1 and 5", g.Name)
			}
			if m.Weight < 0 || m.Weight > 30 {
				return fmt.Errorf("gateway group %s: the weight must be between 1 and 30", g.Name)
			}
		}
	}
	if err := c.checkGateway(r.Default); err != nil {
		return err
	}
	ids = map[string]bool{}
	to := map[netip.Prefix]bool{}
	for _, s := range r.Static {
		if !reID.MatchString(s.ID) || ids[s.ID] {
			return fmt.Errorf("static route ID %q is invalid or duplicated", s.ID)
		}
		ids[s.ID] = true
		p, err := ParseAddress(s.Network)
		if err != nil {
			return err
		}
		if p.Bits() == 0 || p.Addr().IsLinkLocalUnicast() || p.Addr().IsMulticast() || p.Addr().IsLoopback() {
			return fmt.Errorf("static route: %s cannot be a destination. For everything, choose the default gateway instead", s.Network)
		}
		if to[p] {
			return fmt.Errorf("there are two static routes to %s", s.Network)
		}
		to[p] = true
		if err := plainText("description", s.Description); err != nil {
			return err
		}
		if c.isWAN(s.Via) {
			continue
		}
		a, err := netip.ParseAddr(s.Via)
		if err != nil || a.Zone() != "" || a.Is4In6() || a.IsUnspecified() || a.IsLoopback() || a.IsMulticast() || a.IsLinkLocalUnicast() {
			return fmt.Errorf("static route to %s: %q is neither a WAN nor the address of a router", s.Network, s.Via)
		}
		if a.Is4() != p.Addr().Is4() {
			return fmt.Errorf("static route to %s: destination and router are not both IPv4 or both IPv6", s.Network)
		}
		if p.Contains(a) {
			return fmt.Errorf("static route to %s: the router %s is inside that network itself", s.Network, s.Via)
		}
	}
	return nil
}

// ForgetWANs removes every reference to WANs and gateway groups that are gone.
// Traffic that had to use one of them and no other way loses its rule.
func (c *Config) ForgetWANs() (dropped int) {
	r := &c.Routing
	var groups []GatewayGroup
	for _, g := range r.Groups {
		g.Members = slices.DeleteFunc(slices.Clone(g.Members), func(m GroupMember) bool { return !c.isWAN(m.WAN) })
		if len(g.Members) > 0 {
			groups = append(groups, g)
		}
	}
	r.Groups = groups
	if c.checkGateway(r.Default) != nil {
		r.Default = ""
	}
	r.Static = slices.DeleteFunc(slices.Clone(r.Static), func(s StaticRoute) bool { _, err := netip.ParseAddr(s.Via); return err != nil && !c.isWAN(s.Via) })
	for k := range c.Interfaces {
		if v := &c.Interfaces[k].IPv6; v.From != "" && !c.isWAN(v.From) {
			v.From = ""
		}
	}
	n := len(c.Rules)
	c.Rules = slices.DeleteFunc(c.Rules, func(x Rule) bool { return x.GatewayStrict && c.checkGateway(x.Gateway) != nil })
	for k := range c.Rules {
		if c.checkGateway(c.Rules[k].Gateway) != nil {
			c.Rules[k].Gateway = ""
		}
	}
	return n - len(c.Rules)
}
