package config

import (
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strconv"
	"strings"
)

// Guests tells devices that were never seen apart, and says what a guest may
// do. Which device is which is kept outside the configuration, as it changes
// while running. Only Zone opens anything; the rest takes away.
type Guests struct {
	Enabled bool     `json:"enabled,omitempty"`
	Watch   []string `json:"watch,omitempty"` // interface IDs; none: every network but WAN
	Auto    bool     `json:"auto,omitempty"`  // a new device is a guest at once
	Quiet   bool     `json:"quiet,omitempty"` // no message about a new device
	// A network that is for guests only: every device there is one, watched or
	// not. Interface ID. Made: it was made for this, so it is let out without
	// a rule of its own and goes away with the choice; one that was there
	// before keeps to its own rules.
	Zone string `json:"zone,omitempty"`
	Made bool   `json:"made,omitempty"`
	// What a guest may do. The admin page and SSH are never among it.
	NoInternet bool     `json:"no_internet,omitempty"`
	Networks   []string `json:"networks,omitempty"` // interface IDs of own networks it may reach
	Except     []string `json:"except,omitempty"`   // addresses of own networks it may reach, such as a printer
	Ports      string   `json:"ports,omitempty"`    // of the Internet; empty: every port
	Rate       int      `json:"rate,omitempty"`     // Mbit/s for each guest, each way; 0: no limit
	Schedule   string   `json:"schedule,omitempty"` // when the Internet is allowed; empty: always
	ForgetDays int      `json:"forget_days,omitempty"`

	// Set while running, on the copy the rules are made of: the devices that
	// are guests, the addresses they have now, the blocked ones, and whether
	// the schedule is off.
	Members   []string `json:"-"`
	Addresses []string `json:"-"`
	Blocked   []string `json:"-"`
	Off       bool     `json:"-"`
}

// PortList gives the ports of the Internet a guest may use.
func (g Guests) PortList() (out []string, err error) {
	for _, p := range strings.FieldsFunc(g.Ports, func(r rune) bool { return r == ',' || r == ' ' }) {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 {
			return nil, fmt.Errorf("guests: %q is not a port", p)
		}
		out = append(out, strconv.Itoa(n))
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

func (c *Config) validateGuests() error {
	g := c.Guests
	for _, id := range slices.Concat(g.Watch, g.Networks) {
		if i := c.Iface(id); i == nil || i.Type == "wan" {
			return fmt.Errorf("guests: %q is not a network of your own", id)
		}
	}
	if g.Zone != "" {
		// Not the main LAN: it may sign in to the firewall.
		if i := c.Iface(g.Zone); i == nil || i.Type != "lan" || i.ID == "lan" || i.Mode != "static" {
			return errors.New("guests: the guest network must be another local network with a static address")
		}
	}
	if len(g.Except) > 100 {
		return errors.New("guests: at most 100 addresses")
	}
	for _, a := range g.Except {
		if _, err := netip.ParsePrefix(a); err == nil {
			continue
		}
		if x, err := netip.ParseAddr(a); err != nil || x.Zone() != "" {
			return fmt.Errorf("guests: %q is not an IP address or a network", a)
		}
	}
	if _, err := g.PortList(); err != nil {
		return err
	}
	if g.Rate < 0 || g.Rate > 10000 {
		return errors.New("guests: the speed is 0 to 10000 Mbit/s")
	}
	if g.ForgetDays < 0 || g.ForgetDays > 3650 {
		return errors.New("guests: forget after 0 to 3650 days")
	}
	if g.Schedule != "" && c.Schedule(g.Schedule) == nil {
		return errors.New("guests: that schedule does not exist")
	}
	return nil
}
