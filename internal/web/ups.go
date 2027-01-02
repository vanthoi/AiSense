package web

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"time"

	"aisense/internal/compile"
	"aisense/internal/notify"
	"aisense/internal/trace"
	"aisense/internal/ups"
)

type upsState struct {
	mu     sync.Mutex
	status ups.Status
	known  bool
	since  time.Time // on battery since, zero on mains
	due    int       // reads in a row that called for a shutdown
	silent int       // reads in a row without an answer
	down   bool      // the shutdown was ordered
}

// look takes one reading and says why to shut down now, "" if not.
func (u *upsState) look(s ups.Status, err error, now time.Time, percent, minutes int) (why string, events []string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if err != nil {
		// Nothing known: never a reason to shut down, and the count starts over.
		u.due = 0
		if u.silent++; u.silent == 6 {
			events = append(events, "The UPS does not answer: "+err.Error())
		}
		u.known = false
		return "", events
	}
	if u.silent >= 6 {
		events = append(events, "The UPS answers again")
	}
	u.silent, u.status, u.known = 0, s, true
	switch {
	case s.OnBattery() && u.since.IsZero():
		u.since = now
		events = append(events, "Power failed: the UPS runs on its battery")
	case !s.OnBattery() && !u.since.IsZero():
		u.since, u.down = time.Time{}, false
		events = append(events, "Power is back")
	}
	var after time.Duration
	if !u.since.IsZero() {
		after = now.Sub(u.since)
	}
	reason := ups.Why(s, after, percent, minutes)
	if reason == "" {
		u.due = 0
		return "", events
	}
	// Twice in a row: one odd reading must not switch the firewall off.
	if u.due++; u.due < 2 || u.down {
		return "", events
	}
	u.down = true
	return reason, events
}

// WatchUPS shuts the machine down before the battery of the UPS is empty.
func (s *Server) WatchUPS(ctx context.Context) {
	for t := time.NewTicker(10 * time.Second); ; {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		c := s.live()
		target := compile.UPSTarget(c)
		if target == "" {
			s.ups.mu.Lock()
			s.ups.status, s.ups.known, s.ups.since, s.ups.due, s.ups.silent, s.ups.down = ups.Status{}, false, time.Time{}, 0, 0, false
			s.ups.mu.Unlock()
			continue
		}
		st, err := ups.Read(ctx, target)
		why, events := s.ups.look(st, err, time.Now(), c.UPS.Percent, c.UPS.Minutes)
		if why != "" {
			events = append(events, "Shutting down because "+why)
		}
		for _, e := range events {
			trace.Warnf("UPS: %s", e)
		}
		if len(events) > 0 && len(notify.Channels(c.Notify)) > 0 {
			var list []notify.Event
			for _, e := range events {
				level := notify.Danger
				if strings.Contains(e, "back") {
					level = notify.Good
				}
				list = append(list, notify.Event{Kind: "power", Text: e, Level: level})
			}
			// Told at once: there may be no later.
			s.Reporter.Look(c.Notify, s.Eng.Time(), nil, list)
			send, cancel := context.WithTimeout(ctx, 20*time.Second)
			s.Reporter.Flush(send, c.Notify, c.Hostname)
			cancel()
		}
		if why != "" {
			if err := s.Eng.Power("poweroff"); err != nil {
				trace.Errorf("UPS: the machine could not be shut down: %v", err)
				s.ups.mu.Lock()
				s.ups.down = false // try again
				s.ups.mu.Unlock()
			}
		}
	}
}

func (s *Server) upsView(*http.Request) (any, error) {
	_, missing := lookProgram("upsc")
	s.ups.mu.Lock()
	defer s.ups.mu.Unlock()
	var since int64
	if !s.ups.since.IsZero() {
		since = int64(time.Since(s.ups.since).Seconds())
	}
	return map[string]any{"installed": missing == nil, "known": s.ups.known, "status": s.ups.status, "on_battery_seconds": since}, nil
}
