package web

import (
	"strings"
	"testing"
	"time"

	"aisense/internal/engine"
)

// Told at once, then at most once an hour, then that it is over.
func TestAttackNotices(t *testing.T) {
	var a attack
	now := time.Now()
	ban := []engine.Ban{{IP: "203.0.113.5", Reason: "port scan"}}
	var said []string
	for minute := range 300 { // an address a minute for two and a half hours, then quiet
		var fresh []engine.Ban
		if minute < 150 {
			fresh = ban
		}
		for _, s := range a.look(now.Add(time.Duration(minute)*time.Minute), time.Hour, fresh) {
			said = append(said, s)
		}
	}
	if len(said) != 5 || !strings.HasPrefix(said[0], "1 addresses") || !strings.HasPrefix(said[1], "The attack goes on: 60 ") || !strings.HasSuffix(said[4], "150 addresses were blocked in all") {
		t.Fatal(len(said), said)
	}
	a = attack{}
	if n := len(a.look(now, time.Hour, ban)) + len(a.look(now.Add(2*time.Hour), time.Hour, nil)); n != 1 {
		t.Fatal("a single probe was told", n, "times")
	}
}
