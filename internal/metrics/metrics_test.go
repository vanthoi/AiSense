package metrics

import (
	"path/filepath"
	"testing"
	"time"
)

func TestStore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "m")
	s := Open(path)
	now := time.Unix(1_800_000_000, 0)
	for i := keepMinutes + 100; i > 0; i-- {
		v := map[string]float64{"cpu": 10, "states": 4}
		if i == 30 {
			v["cpu"] = 90 // one busy minute
		}
		s.Add(Sample{T: now.Add(-time.Duration(i-1) * time.Minute).Unix(), V: v})
	}
	if len(s.Minutes) != keepMinutes || len(s.Hours) < 169 {
		t.Fatal(len(s.Minutes), len(s.Hours))
	}
	h := s.Since(now, time.Hour, 500)
	if c := h.Stats["cpu"]; len(h.Samples) != 61 || c.Max != 90 || c.Min != 10 || c.Last != 10 || c.P95 != 10 {
		t.Error("an hour", len(h.Samples), c)
	}
	d := s.Since(now, 24*time.Hour, 200)
	if len(d.Samples) > 200 || d.Hourly || d.Stats["cpu"].Max != 90 {
		t.Error("thinning must not hide the peak", len(d.Samples), d.Stats["cpu"])
	}
	if y := s.Since(now, 30*24*time.Hour, 500); !y.Hourly || len(y.Samples) != len(s.Hours) {
		t.Error("a month is read from the hours", len(y.Samples))
	}
	s.save()
	if o := Open(path); len(o.Minutes) != keepMinutes {
		t.Error("not kept")
	}
}
