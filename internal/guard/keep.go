package guard

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"time"

	"aisense/internal/engine"
	"aisense/internal/trace"
)

// The chart and the alarms live in memory and are written now and then, a few
// kilobytes, so that an update or a restart does not empty them.
const saveEvery = 10 * time.Minute

type kept struct {
	Minutes []keptMinute `json:"minutes"`
	Alarms  []Alarm      `json:"alarms"`
	Blocked float64      `json:"usual_blocked"`
}

type keptMinute struct {
	Time time.Time         `json:"time"`
	Sum  map[string]uint64 `json:"sum"`
	Who  []Who             `json:"who,omitempty"`
}

// Restore reads what Save wrote to file, and makes Save write there.
func (m *Monitor) Restore(file string, now time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.file = file
	var k kept
	b, err := os.ReadFile(file)
	if err == nil {
		err = json.Unmarshal(b, &k)
	}
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			trace.Warnf("attack protection: reading the past hour: %v", err)
		}
		return
	}
	m.alarms, m.blocked = k.Alarms, k.Blocked
	for _, x := range k.Minutes {
		if now.Sub(x.Time) >= time.Hour || x.Time.After(now) {
			continue
		}
		// The minutes nobody counted stay in the chart, as empty ones.
		for n := len(m.minutes); n > 0 && x.Time.Sub(m.minutes[n-1].Time) >= 2*time.Minute; n++ {
			m.minutes = append(m.minutes, Minute{Time: m.minutes[n-1].Time.Add(time.Minute), sum: map[string]uint64{}})
		}
		if x.Sum == nil {
			x.Sum = map[string]uint64{}
		}
		old := minute(x.Time, x.Sum)
		old.Who = x.Who
		m.minutes = append(m.minutes, old)
	}
	for n := len(m.minutes); n > 0 && now.Sub(m.minutes[n-1].Time) >= 2*time.Minute; n++ {
		m.minutes = append(m.minutes, Minute{Time: m.minutes[n-1].Time.Add(time.Minute), sum: map[string]uint64{}})
	}
	m.minutes = m.minutes[max(0, len(m.minutes)-60):]
}

// Save writes the past hour. It does nothing before Restore.
func (m *Monitor) Save() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.file == "" {
		return
	}
	k := kept{Alarms: m.alarms, Blocked: m.blocked}
	for _, x := range m.minutes {
		k.Minutes = append(k.Minutes, keptMinute{x.Time, x.sum, x.Who})
	}
	b, err := json.Marshal(k)
	if err == nil {
		err = engine.WriteFile(m.file, b, 0o600)
	}
	if err != nil {
		trace.Warnf("attack protection: keeping the past hour: %v", err)
	}
}
