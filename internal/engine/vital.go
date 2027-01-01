package engine

import (
	"errors"
	"net/netip"
	"slices"
	"strings"
	"time"

	"aisense/internal/compile"
	"aisense/internal/config"
	"aisense/internal/sysinfo"
)

// lines gives the addresses of the interfaces and their gateways. Tests replace
// it.
var lines = func(c *config.Config) (own, gateways []string) {
	for _, d := range sysinfo.Details(c) {
		own = append(own, d.Addresses...)
		gateways = append(gateways, d.Gateway, d.Gateway6)
	}
	return own, gateways
}

// vital says why an address must never be blocked, "" if it may.
func vital(c *config.Config, who netip.Prefix) string {
	has := func(s string) bool {
		s, _, _ = strings.Cut(s, "/")
		s, _, _ = strings.Cut(s, "#")
		s, _, _ = strings.Cut(s, "%")
		a, err := netip.ParseAddr(s)
		return err == nil && who.Contains(a)
	}
	own, gateways := lines(c)
	for _, s := range own {
		if has(s) {
			return "an address of this firewall"
		}
	}
	for _, s := range gateways {
		if has(s) {
			return "a gateway of this firewall"
		}
	}
	for _, s := range c.DNS.Upstreams {
		if has(s) {
			return "a name server of this firewall"
		}
	}
	return ""
}

var shared = netip.MustParsePrefix("100.64.0.0/10")

// BlockOutside blocks an address of the Internet that a detector reported.
// Nothing of a private network is ever taken, and nothing this firewall needs.
func (e *Engine) BlockOutside(ip string, d time.Duration) error {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return errors.New("that is not an IP address")
	}
	a = a.Unmap().WithZone("")
	if !a.IsGlobalUnicast() || config.Private(a) || shared.Contains(a) || e.Inside(a) {
		return errors.New("only addresses of the Internet can be blocked this way")
	}
	if d < time.Minute || d > 24*time.Hour {
		return errors.New("the blocking time must be between 1 minute and 1 day")
	}
	// A block that lasts longer already stays: banning again replaces it, and a
	// detector also sees what the firewall dropped from a blocked address.
	until := time.Now().Add(d)
	if l, err := e.Bans(); err == nil && slices.ContainsFunc(l, func(b Ban) bool { return b.Set != compile.BanAdmin && b.covers(a) && b.Until.After(until) }) {
		return nil
	}
	return e.Ban(a.String(), compile.BanFound, d)
}
