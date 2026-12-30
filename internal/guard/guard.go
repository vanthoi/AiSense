// Package guard watches how much the attack protection has to do and tells the
// admin when something unusual happens.
package guard

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"aisense/internal/engine"
	"aisense/internal/trace"
)

const (
	step  = 10 * time.Second
	quiet = 30 * time.Minute // between two reports of the same kind
	learn = 5 * time.Minute  // before "unusual" means anything
)

// Minute is what was stopped within one minute.
type Minute struct {
	Time    time.Time `json:"time"`
	Blocked uint64    `json:"blocked"` // matched no rule
	Stopped uint64    `json:"stopped"` // by the attack protection
	// Kinds tells the stopped ones apart, so that the page can say why.
	Kinds map[string]uint64 `json:"kinds,omitempty"`
	// Who lists the addresses that were blocked in this minute.
	Who []Who `json:"who,omitempty"`
	sum map[string]uint64
}

// Who is an address and why it was blocked.
type Who struct {
	IP     string `json:"ip"`
	Reason string `json:"reason"`
}

// Enough to see what goes on; a scan from thousands of addresses adds no more.
const whoKept = 5

func minute(t time.Time, sum map[string]uint64) Minute {
	m := Minute{Time: t, Blocked: sum["g_c_blocked"], sum: sum}
	for _, k := range []string{"banned", "login", "nat", "flood"} {
		if n := sum["g_c_"+k]; n > 0 {
			if m.Kinds == nil {
				m.Kinds = map[string]uint64{}
			}
			m.Kinds[k], m.Stopped = n, m.Stopped+n
		}
	}
	return m
}

type Alarm struct {
	Time   time.Time `json:"time"`
	What   string    `json:"what"`
	Detail string    `json:"detail"`
}

type View struct {
	State   string            `json:"state"` // off | calm | probed | attack
	Hour    map[string]uint64 `json:"hour"`  // packets by counter in the last hour
	Minutes []Minute          `json:"minutes"`
	Alarms  []Alarm           `json:"alarms"` // newest first
}

type Monitor struct {
	Eng         *engine.Engine
	Counters    func() (map[string]uint64, error)
	Connections func() float64
	Bans        func() ([]engine.Ban, error)
	blockedNow  map[string]bool // addresses already noted; nil before the first look

	mu      sync.Mutex
	started time.Time
	last    map[string]uint64
	minutes []Minute // oldest first
	normal  float64  // usual number of open connections
	blocked float64  // usual number of blocked packets per minute
	told    map[string]time.Time
	alarms  []Alarm
	file    string // where the past hour is kept over a restart, see Restore
	saved   time.Time
}

func New(e *engine.Engine) *Monitor {
	return &Monitor{Eng: e, Counters: engine.NFT{}.Counters, Connections: connections, Bans: e.Bans}
}

func connections() float64 {
	b, _ := os.ReadFile("/proc/sys/net/netfilter/nf_conntrack_count")
	n, _ := strconv.ParseFloat(strings.TrimSpace(string(b)), 64)
	return n
}

func (m *Monitor) Loop(ctx context.Context) {
	for t := time.NewTicker(step); ; {
		now := time.Now()
		m.Check(now)
		if now.Sub(m.saved) >= saveEvery {
			m.saved = now
			m.Save()
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// sample adds what was counted since the last time. The caller holds the lock.
func (m *Monitor) sample(now time.Time) bool {
	c, err := m.Counters()
	if err != nil {
		trace.Detail("attack protection: reading the counters: %v", err)
		return false // the integrity check reports a missing table
	}
	first := m.last == nil
	if first {
		m.started, m.told, m.normal = now, map[string]time.Time{}, m.Connections()
	}
	if n := len(m.minutes); n == 0 || now.Sub(m.minutes[n-1].Time) >= time.Minute {
		if n > 0 {
			m.blocked += (float64(m.minutes[n-1].Blocked) - m.blocked) / 20
		}
		m.minutes = append(m.minutes, Minute{Time: now, sum: map[string]uint64{}})
		m.minutes = m.minutes[max(0, len(m.minutes)-60):]
	}
	cur := &m.minutes[len(m.minutes)-1]
	for k, v := range c {
		d := v - m.last[k]
		if v < m.last[k] { // counted from zero again
			d = v
		}
		if first {
			d = 0
		}
		cur.sum[k] += d
	}
	who := cur.Who
	*cur = minute(cur.Time, cur.sum)
	cur.Who = who
	m.last = c
	return true
}

// BeforeLoad is called when the rules are about to be replaced, which sets all
// counters to zero.
func (m *Monitor) BeforeLoad() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.sample(time.Now()) {
		m.last = map[string]uint64{}
	}
}

// note puts the addresses blocked since the last look into the current minute.
// Those blocked before the first look, or by hand, tell of no attack now. The
// caller holds the lock.
func (m *Monitor) note(bans []engine.Ban) {
	now := map[string]bool{}
	for _, b := range bans {
		now[b.IP] = true
		if m.blockedNow == nil || m.blockedNow[b.IP] || b.Reason == "Blocked by hand" || len(m.minutes) == 0 {
			continue
		}
		if cur := &m.minutes[len(m.minutes)-1]; len(cur.Who) < whoKept {
			cur.Who = append(cur.Who, Who{b.IP, b.Reason})
		}
	}
	m.blockedNow = now
}

// Check reads the counters and looks for anything unusual.
func (m *Monitor) Check(now time.Time) {
	cfg, _ := m.Eng.Live() // before the lock: the engine calls BeforeLoad under its own
	open := m.Connections()
	var bans []engine.Ban
	looked := false
	if m.Bans != nil {
		var err error
		if bans, err = m.Bans(); err != nil {
			trace.Detail("attack protection: reading the blocked addresses: %v", err)
		}
		looked = err == nil
	}
	m.mu.Lock()
	var report []Alarm
	defer func() {
		m.mu.Unlock()
		for _, a := range report {
			m.Eng.Note(a.What, a.Detail, nil)
		}
	}()
	if !m.sample(now) {
		return
	}
	if looked {
		m.note(bans)
	}
	cur := &m.minutes[len(m.minutes)-1]
	if cfg.Protect.Disabled {
		return
	}
	alarm := func(what, format string, args ...any) {
		if t, ok := m.told[what]; ok && now.Sub(t) < quiet {
			return
		}
		m.told[what] = now
		a := Alarm{now, what, fmt.Sprintf(format, args...)}
		m.alarms = slices.Insert(m.alarms, 0, a)
		m.alarms = m.alarms[:min(len(m.alarms), 50)]
		trace.Warnf("attack protection: %s: %s", a.What, a.Detail)
		if !cfg.Protect.NoAlerts {
			report = append(report, a)
		}
	}
	if n := cur.sum["g_c_login"]; n > 0 {
		alarm("Someone tries many SSH logins", "%d attempts stopped", n)
	}
	if n := cur.sum["g_c_flood"]; n >= 50 {
		alarm("Flood of connections from the Internet", "%d packets stopped within a minute", n)
	}
	if n := cur.sum["g_c_nat"]; n >= 50 {
		alarm("One address opens too many connections to a forwarded port", "%d connections stopped within a minute", n)
	}
	if now.Sub(m.started) >= learn {
		if n := float64(cur.Blocked); n > max(600, 8*m.blocked) {
			alarm("Unusually many blocked packets", "%.0f within a minute, usually %.0f", n, m.blocked)
		}
		if open > max(2000, 4*m.normal) {
			alarm("The number of open connections rose suddenly", "%.0f now, usually %.0f", open, m.normal)
		}
	}
	m.normal += (open - m.normal) * float64(step) / float64(30*time.Minute)
}

// State sums up the situation in one word.
func (m *Monitor) State() string { return m.View().State }

func (m *Monitor) View() View {
	cfg, _ := m.Eng.Live()
	m.mu.Lock()
	defer m.mu.Unlock()
	v := View{State: "calm", Hour: map[string]uint64{}, Minutes: slices.Clone(m.minutes), Alarms: append([]Alarm{}, m.alarms...)}
	for _, x := range m.minutes {
		for k, n := range x.sum {
			v.Hour[k] += n
		}
	}
	if v.Hour["g_c_scan"]+v.Hour["g_c_banned"] > 0 {
		v.State = "probed"
	}
	if len(m.alarms) > 0 && time.Since(m.alarms[0].Time) < 10*time.Minute {
		v.State = "attack"
	}
	if cfg.Protect.Disabled {
		v.State = "off"
	}
	return v
}
