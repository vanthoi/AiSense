package web

import (
	"path/filepath"
	"testing"
	"time"

	"aisense/internal/engine"
	"aisense/internal/sysinfo"
)

func TestAlerts(t *testing.T) {
	s := &Server{SeenFile: filepath.Join(t.TempDir(), "seen")}
	now := time.Now()
	incidents := []engine.Incident{
		{Time: now.Add(-time.Minute), What: "A machine inside your network guesses passwords", Fixed: true},
		{Time: now.Add(-2 * time.Minute), What: "A machine inside your network guesses passwords", Fixed: true},
		{Time: now.Add(-time.Hour), What: "A service had stopped and was started again", Fixed: true},
		{Time: now.Add(-time.Hour), What: "A service has stopped and does not start"},
		{Time: now.Add(-30 * 24 * time.Hour), What: "Rules in the kernel were changed outside AiSense", Fixed: true},
	}
	got := s.alerts(incidents, sysinfo.Status{}, now)
	if len(got) != 2 || got[0].Page != "protect" || got[1].Text != "A service has stopped and does not start" {
		t.Fatalf("%+v", got)
	}
	if _, err := s.seeAlerts(nil); err != nil {
		t.Fatal(err)
	}
	if got := s.alerts(incidents, sysinfo.Status{}, now); len(got) != 0 {
		t.Error("seen events stay:", got)
	}
	full := sysinfo.Status{States: 90, StatesMax: 100}
	if got := s.alerts(nil, full, now); len(got) != 1 {
		t.Error("a full table:", got)
	}
	hot := sysinfo.Status{MemUsed: 96, MemTotal: 100}
	hot.Machine.Temp = 90
	if got := s.alerts(nil, hot, now); len(got) != 2 {
		t.Error("a full memory and a hot processor:", got)
	}
}
