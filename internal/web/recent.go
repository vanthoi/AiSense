package web

import (
	"context"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"aisense/internal/config"
)

// The graph of the overview shows the last five minutes of the WANs. The
// firewall measures them itself, so the line has no holes for the time a
// browser was on another tab, and is there as soon as the page opens.
const (
	recentStep = 3 * time.Second
	recentKept = int(5*time.Minute/recentStep) + 1
)

type recentTraffic struct {
	mu   sync.Mutex
	list [][3]int64 // time in milliseconds, bytes a second received and sent
	last map[string][2]uint64
	at   time.Time
}

// add takes the counters of every WAN device, received and sent, read at now.
func (r *recentTraffic) add(now time.Time, counters map[string][2]uint64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var sum [2]float64
	seen, secs := false, now.Sub(r.at).Seconds()
	for dev, c := range counters {
		// A device that was made anew counts from nothing again.
		if p, ok := r.last[dev]; ok && secs > 0 && c[0] >= p[0] && c[1] >= p[1] {
			sum[0], sum[1], seen = sum[0]+float64(c[0]-p[0])/secs, sum[1]+float64(c[1]-p[1])/secs, true
		}
	}
	r.last, r.at = counters, now
	if seen {
		r.list = append(r.list, [3]int64{now.UnixMilli(), int64(sum[0]), int64(sum[1])})
		r.list = r.list[max(0, len(r.list)-recentKept):]
	}
}

func (r *recentTraffic) get() [][3]int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([][3]int64{}, r.list...)
}

func wanCounters(c *config.Config) map[string][2]uint64 {
	out := map[string][2]uint64{}
	for _, w := range c.WANs() {
		if w.Disabled {
			continue
		}
		var n [2]uint64
		ok := true
		for i, f := range []string{"rx_bytes", "tx_bytes"} {
			b, err := os.ReadFile("/sys/class/net/" + w.L3() + "/statistics/" + f)
			v, err2 := strconv.ParseUint(strings.TrimSpace(string(b)), 10, 64)
			n[i], ok = v, ok && err == nil && err2 == nil
		}
		if ok {
			out[w.L3()] = n
		}
	}
	return out
}

// MeasureTraffic samples the WANs until ctx ends.
func (s *Server) MeasureTraffic(ctx context.Context) {
	tick := time.NewTicker(recentStep)
	defer tick.Stop()
	for {
		c, _ := s.Eng.Live()
		s.recent.add(time.Now(), wanCounters(c))
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
