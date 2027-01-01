// Package gateway spreads traffic over several WANs. It watches whether each
// of them works, and keeps the routing tables that packets marked by the
// firewall (see compile/routes.go) are sent through. It also sets static
// routes. With one WAN and no static route it changes nothing.
package gateway

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/netip"
	"slices"
	"sync"
	"time"

	"aisense/internal/compile"
	"aisense/internal/config"
	"aisense/internal/sysinfo"
	"aisense/internal/trace"
)

const (
	steady = 5 // seconds a WAN has to work before it is used again
	recent = 50

	// With one WAN there is no other way to move to: it is pinged less often,
	// and needs as much longer without an answer to count as down.
	aloneEvery = 5 * time.Second
	aloneDown  = 30 // seconds, at least
)

var defaultMonitors = []netip.Addr{netip.MustParseAddr("1.1.1.1"), netip.MustParseAddr("8.8.8.8"), netip.MustParseAddr("2606:4700:4700::1111"), netip.MustParseAddr("2001:4860:4860::8888")}

// Line is the state of a WAN in one address family.
type Line struct {
	State   string    `json:"state"` // up | down | none: it has no such addresses
	Why     string    `json:"why,omitempty"`
	Gateway string    `json:"gateway,omitempty"`
	Pinged  bool      `json:"pinged"`
	Loss    int       `json:"loss"`
	Delay   float64   `json:"delay"`            // milliseconds
	Target  string    `json:"target,omitempty"` // the address that time is to
	Since   time.Time `json:"since,omitzero"`
}

type WAN struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Device string `json:"device"`
	Active bool   `json:"active"` // part of the default way
	V4     Line   `json:"v4"`
	V6     Line   `json:"v6"`
}

type Event struct {
	Time time.Time `json:"time"`
	Name string    `json:"name"`
	Up   bool      `json:"up"`
	Why  string    `json:"why"`
}

// View is what the page shows.
type View struct {
	WANs     []WAN               `json:"wans"`
	Groups   map[string][]string `json:"groups"`   // WANs in use, by group
	Problems map[string]string   `json:"problems"` // of static routes, by ID
	Events   []Event             `json:"events"`   // newest first
}

// line is what is remembered about a WAN in one address family.
type line struct {
	probe  *prober
	up     bool
	known  bool
	good   int // seconds in a row
	sent   time.Time
	start  time.Time
	since  time.Time
	view   Line
	reason string
}

type Monitor struct {
	live  func() *config.Config
	mu    sync.Mutex
	view  View
	lines map[string]*line // "wan 4"
	fail  string
	used  bool                   // the kernel may hold something of ours
	lost  map[string][]time.Time // when each WAN stopped working, lately
}

func New(live func() *config.Config) *Monitor {
	return &Monitor{live: live, lines: map[string]*line{}, used: true, view: View{WANs: []WAN{}, Groups: map[string][]string{}, Problems: map[string]string{}, Events: []Event{}}}
}

// failed remembers that a WAN stopped working.
func (m *Monitor) failed(name string, now time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.lost == nil {
		m.lost = map[string][]time.Time{}
	}
	// Both address families usually go at once: that is one failure.
	l := m.lost[name]
	if len(l) == 0 || now.Sub(l[len(l)-1]) > 2*time.Second {
		m.lost[name] = append(lately(l, now), now)
	}
}

func lately(l []time.Time, now time.Time) []time.Time {
	return slices.DeleteFunc(l, func(t time.Time) bool { return now.Sub(t) > flapWindow })
}

const (
	flapWindow = 15 * time.Minute
	flapCount  = 3
)

// Unstable lists the WANs that keep failing and coming back.
func (m *Monitor) Unstable() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []string
	for name, l := range m.lost {
		m.lost[name] = lately(l, time.Now())
		if len(m.lost[name]) >= flapCount {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

func (m *Monitor) View() View {
	m.mu.Lock()
	defer m.mu.Unlock()
	v := m.view
	v.WANs, v.Events = slices.Clone(v.WANs), slices.Clone(v.Events)
	return v
}

func (m *Monitor) Loop(ctx context.Context) {
	changed := make(chan struct{}, 1)
	go func() {
		for ctx.Err() == nil {
			if err := watch(ctx, changed); err != nil {
				trace.Errorf("watching the network: %v", err)
				time.Sleep(5 * time.Second)
			}
		}
	}()
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		m.step(true)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-changed: // look at once, but several changes together
			time.Sleep(50 * time.Millisecond)
			select {
			case <-changed:
			default:
			}
			m.step(false)
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
		}
	}
}

// step looks at everything once. ping is set once a second.
func (m *Monitor) step(ping bool) {
	c := m.live()
	multi := c.MultiWAN()
	if !multi && len(c.Routing.Static) == 0 && !m.used {
		// Nothing to choose, but the one way out is still measured.
		for _, six := range []bool{false, true} {
			if routes, _, err := read(six); err == nil {
				m.judge(c, six, false, ping, routes)
			}
		}
		m.publish(c, nil)
		return
	}
	var errs string
	problems := map[string]string{}
	groups := map[string][]string{}
	active := map[string]bool{}
	if multi {
		if err := spread(c.Routing.Sticky); err != nil {
			errs = err.Error()
		}
	}
	for _, six := range []bool{false, true} {
		routes, rules, err := read(six)
		if err != nil {
			errs = err.Error()
			continue
		}
		ways, addrs, lost := m.judge(c, six, multi, ping, routes)
		p := makePlan(c, six, ways, addrs)
		bad, err := apply(six, p, routes, rules)
		if err != nil {
			errs = err.Error()
		}
		for _, id := range lost { // after the tables have changed
			if err := forget(six, compile.Mark(id)); err != nil {
				errs = "closing the connections of a WAN: " + err.Error()
			}
		}
		for _, s := range c.Routing.Static {
			n, err := config.ParseAddress(s.Network)
			if err != nil || s.Disabled || n.Addr().Is6() != six {
				continue
			}
			for d, why := range bad {
				if d == s.Network || d == n.String() || n.IsSingleIP() && d == n.Addr().String() {
					problems[s.ID] = why
				}
			}
			if w, ok := ways[s.Via]; ok && !w.has {
				problems[s.ID] = "this WAN has no gateway now"
			}
		}
		if !six {
			groups = p.groups
			for _, id := range p.active {
				active[id] = true
			}
		}
	}
	m.used = errs != "" || multi || len(c.Routing.Static) > 0
	if errs != "" && errs != m.fail {
		trace.Errorf("routing: %s", errs)
	}
	m.fail = errs
	m.mu.Lock()
	m.view.Groups, m.view.Problems = groups, problems
	m.mu.Unlock()
	m.publish(c, active)
}

func key(id string, six bool) string { return id + " " + family(six) }

// monitors lists what to ping in one address family. Own addresses of only one
// family decide for the other as well.
func monitors(h config.Health, six bool) (l []netip.Addr, follow bool) {
	from := defaultMonitors
	if len(h.Monitor) > 0 {
		from = nil
		for _, s := range h.Monitor {
			if a, err := netip.ParseAddr(s); err == nil {
				from = append(from, a)
			}
		}
	}
	for _, a := range from {
		if a.Is6() == six {
			l = append(l, a)
		}
	}
	return l, len(l) == 0
}

// judge finds the way each WAN offers and whether it works. lost are those
// that just stopped working.
func (m *Monitor) judge(c *config.Config, six, multi, ping bool, routes []route) (ways map[string]way, addrs map[string][]netip.Addr, lost []string) {
	ways, addrs = map[string]way{}, map[string][]netip.Addr{}
	now := time.Now()
	seen := map[string]bool{}
	for _, w := range c.WANs() {
		k := key(w.ID, six)
		seen[k] = true
		l := m.lines[k]
		if l == nil {
			l = &line{since: now}
			m.lines[k] = l
		}
		dev := w.L3()
		x := way{id: w.ID, off: w.Disabled || w.Health.ForceDown}
		best := -1
		for _, r := range routes {
			if r.Table == "" && r.Dst == "default" && r.Type == "" && (best < 0 || r.Metric < best) {
				for _, h := range append(r.Nexthops, r.nexthop) {
					if h.Dev == dev {
						x.hop, x.has, best = h.hop(), true, r.Metric
						x.weight = 1
						break
					}
				}
			}
		}
		card, err := net.InterfaceByName(dev)
		link := err == nil && card.Flags&net.FlagRunning != 0
		for _, p := range sysinfo.Prefixes(dev) {
			if a := p.Addr().Unmap().WithZone(""); !a.IsLinkLocalUnicast() && a.Is6() == six {
				addrs[w.ID] = append(addrs[w.ID], a)
			}
		}
		v := Line{Gateway: x.via}
		if x.has && v.Gateway == "" {
			v.Gateway = dev
		}
		targets, follow := monitors(w.Health, six)
		// Pings would keep a connection open that should close when idle.
		quiet := w.Health.Off || w.Mode == "pppoe" && w.PPPoE.OnDemand
		wantProbe := !x.off && link && x.has && !quiet && !follow
		if l.probe != nil && (!wantProbe || l.probe.index != card.Index) {
			l.probe.close()
			l.probe = nil
		}
		if wantProbe && l.probe == nil {
			l.sent = time.Time{}
			if l.probe, err = newProber(card, six); err != nil {
				trace.Errorf("%s cannot be watched: %v", w.Name, err)
				l.probe = nil
			}
			l.start = now
		}
		up, why := true, ""
		switch {
		case w.Disabled:
			up, why = false, "Turned off"
		case w.Health.ForceDown:
			up, why = false, "Marked as down"
		case err != nil && w.Mode == "pppoe" && card == nil:
			up, why = false, "PPPoE is not connected"
		case !link:
			up, why = false, "No cable"
		case !x.has:
			up, why = false, "No gateway"
			if len(addrs[w.ID]) == 0 {
				why = "No address yet"
			}
		case l.probe != nil:
			// Half a second early counts: the ticks are not exact.
			if ping && (multi || now.Sub(l.sent) > aloneEvery-time.Second/2) {
				l.probe.send(targets)
				l.sent = now
			}
			last, loss, delay, best := l.probe.result(now)
			v.Pinged, v.Loss, v.Delay = true, loss, float64(delay.Microseconds())/1000
			v.Target = ""
			if delay > 0 {
				v.Target = best.String()
			}
			h := w.Health
			if !multi {
				h.Down = max(h.EffectiveDown(), aloneDown)
			}
			up, why = l.answers(h, now, last, loss, delay)
			if ping {
				if up {
					l.good++
				} else {
					l.good = 0
				}
			}
			// Back only when it has worked for a while, or it could go back and forth.
			if up && l.known && !l.up && l.good < steady {
				up, why = false, "Works again, waiting until it is stable"
			}
		case six && follow && !quiet:
			if o := m.lines[key(w.ID, false)]; o != nil && !o.up {
				up, why = false, o.reason
			}
		}
		if !six && follow && !quiet && up { // only IPv6 addresses are monitored
			if o := m.lines[key(w.ID, true)]; o != nil && o.known && o.view.Pinged && !o.up {
				up, why = false, o.reason
			}
		}
		x.up = up
		none := six && !x.has && len(addrs[w.ID]) == 0 && (w.IPv6.Mode == "" || !link)
		if l.known && l.up != up || !l.known {
			l.since = now
			if l.known && !up {
				lost = append(lost, w.ID)
				m.failed(w.Name, now)
			}
			if !none && l.known {
				m.event(w.Name, six, up, why, now)
			}
		}
		l.up, l.known, l.reason = up, true, why
		v.Why, v.Since = why, l.since
		v.State = map[bool]string{true: "up", false: "down"}[up]
		if none {
			v.State, v.Why = "none", ""
		}
		l.view = v
		ways[w.ID] = x
	}
	for k, l := range m.lines {
		if (len(k) > 3 && k[len(k)-2:] == family(six)) && !seen[k] {
			if l.probe != nil {
				l.probe.close()
			}
			delete(m.lines, k)
			lost = append(lost, k[:len(k)-3])
		}
	}
	return ways, addrs, lost
}

// answers judges the pings. A WAN out of use must be clearly better than the
// limit before it counts as working.
func (l *line) answers(h config.Health, now, last time.Time, loss int, delay time.Duration) (bool, string) {
	if last.IsZero() || last.Before(l.start) {
		last = l.start
		if l.known && !l.up { // nothing yet, so it stays out of use
			return false, "No answer from the monitored addresses"
		}
	}
	if now.Sub(last) > time.Duration(h.EffectiveDown())*time.Second {
		return false, "No answer from the monitored addresses"
	}
	limit, most := h.Loss, time.Duration(h.Delay)*time.Millisecond
	if l.known && !l.up {
		limit, most = limit*2/3, most*4/5
	}
	switch {
	case h.Loss > 0 && loss > limit:
		return false, fmt.Sprintf("%d%% of the pings are lost", loss)
	case h.Delay > 0 && delay > most:
		return false, fmt.Sprintf("Answers take %d ms", delay.Milliseconds())
	}
	return true, ""
}

func (m *Monitor) event(name string, six, up bool, why string, now time.Time) {
	if six {
		name += " (IPv6)"
	}
	if up {
		log.Printf("%s works again", name)
	} else {
		trace.Warnf("%s does not work: %s", name, why)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.view.Events = slices.Insert(m.view.Events, 0, Event{now, name, up, why})
	m.view.Events = m.view.Events[:min(len(m.view.Events), recent)]
}

func (m *Monitor) publish(c *config.Config, active map[string]bool) {
	l := []WAN{}
	for _, w := range c.WANs() {
		x := WAN{ID: w.ID, Name: w.Name, Device: w.L3(), Active: active[w.ID] || !c.MultiWAN()}
		if a := m.lines[key(w.ID, false)]; a != nil {
			x.V4 = a.view
		}
		if a := m.lines[key(w.ID, true)]; a != nil {
			x.V6 = a.view
		}
		l = append(l, x)
	}
	m.mu.Lock()
	m.view.WANs = l
	m.mu.Unlock()
}
