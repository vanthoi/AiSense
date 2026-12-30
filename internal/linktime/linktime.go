// Package linktime remembers since when each interface has had its network, or
// has been without it. When it was lost and came back is written to the log.
package linktime

import (
	"context"
	"encoding/json"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"aisense/internal/config"
	"aisense/internal/engine"
	"aisense/internal/pppoe"
	"aisense/internal/trace"
)

// State is what is known about one interface.
type State struct {
	Up    bool      `json:"up"`
	Since time.Time `json:"since"` // of being up or down
	// AtLeast: it was like this already when the watching began.
	AtLeast bool   `json:"at_least,omitempty"`
	Changes uint64 `json:"changes"` // cable changes counted by the kernel
}

// Seen is one look at an interface: has its network, and the cable counter.
type Seen struct {
	Up      bool
	Changes uint64
}

type kept struct {
	Boot  string
	State map[string]*State
}

type Tracker struct {
	mu   sync.Mutex
	path string
	k    kept
}

// Open reads what was kept in path. After a restart of the machine it all
// starts again.
func Open(path, boot string) *Tracker {
	t := &Tracker{path: path}
	if b, err := os.ReadFile(path); err == nil {
		json.Unmarshal(b, &t.k)
	}
	if t.k.Boot != boot || t.k.State == nil {
		t.k = kept{boot, map[string]*State{}}
	}
	return t
}

// Note takes one look. fresh says the machine started a moment ago, so what is
// seen first has been so since then.
func (t *Tracker) Note(seen map[string]Seen, now time.Time, fresh bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	changed := false
	for id, x := range seen {
		s := t.k.State[id]
		if s == nil {
			t.k.State[id] = &State{Up: x.Up, Since: now, AtLeast: !fresh, Changes: x.Changes}
			changed = true
			continue
		}
		switch {
		case s.Up != x.Up:
			if x.Up {
				trace.Warnf("%s: the network is back after %s", id, now.Sub(s.Since).Round(time.Second))
			} else {
				trace.Warnf("%s: the network is lost", id)
			}
			s.Up, s.Since, s.AtLeast, changed = x.Up, now, false, true
		case s.Up && x.Changes >= s.Changes+2: // out and in again between two looks
			trace.Warnf("%s: the cable was out for a moment", id)
			s.Since, s.AtLeast, changed = now, false, true
		}
		if s.Changes != x.Changes {
			s.Changes, changed = x.Changes, true
		}
	}
	for id := range t.k.State {
		if _, ok := seen[id]; !ok {
			delete(t.k.State, id)
			changed = true
		}
	}
	if changed {
		b, _ := json.Marshal(t.k)
		if err := engine.WriteFile(t.path, b, 0o600); err != nil {
			trace.Detail("the times of the interfaces are not saved: %v", err)
		}
	}
}

// View is a State as the page shows it, in seconds so that the clock of the
// browser does not matter.
type View struct {
	Up      bool  `json:"up"`
	For     int64 `json:"for"`
	AtLeast bool  `json:"at_least,omitempty"`
}

func (t *Tracker) View(now time.Time) map[string]View {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := map[string]View{}
	for id, s := range t.k.State {
		out[id] = View{s.Up, max(int64(now.Sub(s.Since)/time.Second), 0), s.AtLeast}
	}
	return out
}

// look reads the interfaces: the network is there with a cable and an address
// others can be reached by. down names WANs the gateway monitor has no Internet
// on.
func look(c *config.Config, down map[string]bool) map[string]Seen {
	out := map[string]Seen{}
	for _, i := range c.Interfaces {
		if i.Disabled {
			continue
		}
		read := func(f string) string {
			b, _ := os.ReadFile("/sys/class/net/" + i.Device + "/" + f)
			return strings.TrimSpace(string(b))
		}
		changes, _ := strconv.ParseUint(read("carrier_changes"), 10, 64)
		x := Seen{Changes: changes}
		if card, err := net.InterfaceByName(i.L3()); err == nil && read("carrier") == "1" && !down[i.ID] {
			l, _ := card.Addrs()
			for _, a := range l {
				if p, err := netip.ParsePrefix(a.String()); err == nil && !p.Addr().IsLinkLocalUnicast() && p.Addr().Unmap() != pppoe.WaitAddr {
					x.Up = true
				}
			}
		}
		out[i.ID] = x
	}
	return out
}

// Loop looks every few seconds until ctx ends.
func (t *Tracker) Loop(ctx context.Context, live func() *config.Config, down func() map[string]bool, uptime func() time.Duration) {
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for {
		t.Note(look(live(), down()), time.Now(), uptime() < 3*time.Minute)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
