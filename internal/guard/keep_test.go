package guard

import (
	"path/filepath"
	"testing"
	"time"
)

// The past hour comes back after a restart, with the gap shown as empty.
func TestKeptOverRestart(t *testing.T) {
	file, at := filepath.Join(t.TempDir(), "attacks.json"), time.Now()
	old := &Monitor{}
	old.Restore(file, at)
	old.minutes = []Minute{minute(at.Add(-2*time.Hour), map[string]uint64{}), minute(at, map[string]uint64{"g_c_blocked": 279})}
	old.alarms = []Alarm{{at, "x", "y"}}
	old.Save()
	m := &Monitor{}
	m.Restore(file, at.Add(3*time.Minute+time.Second))
	if len(m.minutes) != 3 || m.minutes[0].Blocked != 279 || m.minutes[2].Blocked != 0 || len(m.alarms) != 1 {
		t.Errorf("%+v %+v", m.minutes, m.alarms)
	}
}
