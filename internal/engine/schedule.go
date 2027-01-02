package engine

import (
	"net/netip"
	"os"
	"strings"
	"time"

	"aisense/internal/compile"
	"aisense/internal/config"
	"aisense/internal/diag"
	"aisense/internal/trace"
)

// now is the time here. The zone is read each time: it can be changed while the
// program runs, which time.Local does not notice.
func (e *Engine) now() time.Time {
	if e.Now != nil {
		return e.Now()
	}
	t := time.Now()
	if b, err := os.ReadFile(e.paths.Localtime); err == nil {
		if l, err := time.LoadLocationFromTZData("Local", b); err == nil {
			t = t.In(l)
		}
	}
	return t
}

func (e *Engine) ruleset(c *config.Config) (string, error) {
	var over []compile.Overlay
	if e.Overlays != nil {
		over = e.Overlays()
	}
	now := e.now()
	x := e.expand(c.At(now))
	if x.Guests.Enabled && e.GuestDevices != nil || x.Guests.Zone != "" {
		y := *x
		if y.Guests.Enabled && e.GuestDevices != nil {
			y.Guests.Members, y.Guests.Addresses, y.Guests.Blocked = e.GuestDevices()
		}
		s := y.Schedule(y.Guests.Schedule)
		y.Guests.Off = s != nil && !s.Active(now)
		x = &y
	}
	return compile.Nftables(x, e.res, over...)
}

// schedules notes which scheduled rules count now, and returns those that have
// just become stricter: a block that began, or a pass that ended. e.mu is held.
func (e *Engine) schedules(c *config.Config) (stricter []config.Rule) {
	now, active := e.now(), map[string]bool{}
	for _, r := range c.Rules {
		s := c.Schedule(r.Schedule)
		if s == nil || !r.Enabled {
			continue
		}
		on := s.Active(now)
		if was, known := e.active[r.ID]; known && was != on && on == (r.Action != "pass") {
			stricter = append(stricter, r)
		}
		active[r.ID] = on
	}
	e.active = active
	return stricter
}

// sources are the networks a rule speaks of; all of its interface when that
// cannot be told.
func sources(c *config.Config, r config.Rule) []netip.Prefix {
	// A network of this machine has its IPv6 addresses too.
	six := func(id string) []netip.Prefix {
		if i := c.Iface(id); i != nil && i.Type != "wan" {
			return linkNets6(i.L3())
		}
		return nil
	}
	if n, ok := c.Networks(r.Src); ok && !r.SrcNot {
		if id, is := strings.CutSuffix(r.Src, ":net"); is {
			n = append(n, six(id)...)
		}
		return n
	}
	ids := []string{r.Interface}
	if r.Interface == config.Floating {
		if ids = r.Ifaces; len(ids) == 0 {
			for _, i := range c.Interfaces {
				ids = append(ids, i.ID)
			}
		}
	}
	if g := c.Group(r.Interface); g != nil {
		ids = g.Members
	}
	var out []netip.Prefix
	for _, id := range ids {
		out = append(out, six(id)...)
		if id == config.PPPoERules {
			n, _ := c.Networks(c.PPPoEServer.Address)
			out = append(out, n...)
		}
		if i := c.Iface(id); i != nil {
			n, _ := c.Networks(i.Address)
			out = append(out, n...)
		}
	}
	return out
}

// cut ends the connections that were let through before these rules changed.
func (e *Engine) cut(c *config.Config, rules []config.Rule) {
	var from []netip.Prefix
	for _, r := range rules {
		from = append(from, sources(c, r)...)
	}
	if len(from) == 0 {
		return
	}
	var own []netip.Addr
	for _, i := range c.Interfaces {
		if p, err := netip.ParsePrefix(i.Address); err == nil {
			own = append(own, p.Addr())
		}
	}
	n, err := diag.Cut(from, own)
	if err != nil {
		trace.Errorf("ending the connections a schedule no longer allows: %v", err)
		return
	}
	trace.Detail("a schedule changed: %d connections ended", n)
}
