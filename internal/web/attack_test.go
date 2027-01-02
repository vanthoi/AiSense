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
	// The first address at once; each hour one line for the reason and the sum;
	// at the end the total.
	if said[0] != "Blocked 203.0.113.5: port scan" || !strings.HasPrefix(said[1], "60 addresses blocked, port scan: 203.0.113.5, ") || !strings.HasSuffix(said[1], ", +50") || said[2] != "The attack goes on: 60 more addresses were blocked" || said[len(said)-1] != "The attack is over: 150 addresses were blocked in all" {
		t.Fatal(len(said), said)
	}
	a = attack{}
	if n := len(a.look(now, time.Hour, ban)) + len(a.look(now.Add(2*time.Hour), time.Hour, nil)); n != 1 {
		t.Fatal("a single probe was told", n, "times")
	}
}
