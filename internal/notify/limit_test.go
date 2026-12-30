package notify

import (
	"context"
	"strings"
	"testing"
	"time"

	"aisense/internal/config"
)

// Messages keep their distance and their number a day, and lose nothing.
func TestLimits(t *testing.T) {
	r := NewReporter()
	now := time.Now()
	r.Now = func() time.Time { return now }
	var got []string
	r.Send = func(_ context.Context, _ config.Notify, _, _, text string) error { got = append(got, text); return nil }
	n := config.Notify{Webhook: config.Webhook{Enabled: true, URL: "https://example.com/x"}, Gap: 10, PerDay: 3}
	say := func(after time.Duration, what string) {
		now = now.Add(after)
		r.Look(n, now, nil, []Event{{Kind: "system", Text: what}})
		r.Flush(context.Background(), n, "fw")
	}
	say(0, "one")
	say(time.Minute, "two")
	say(time.Minute, "three")
	if len(got) != 1 {
		t.Fatal("no distance kept:", got)
	}
	say(10*time.Minute, "four")
	if len(got) != 2 || !strings.Contains(got[1], "two") || !strings.Contains(got[1], "four") {
		t.Fatal("held lines:", got)
	}
	say(time.Hour, "five")
	say(time.Hour, "six")
	if len(got) != 3 {
		t.Fatal("more than a day allows:", got)
	}
	say(24*time.Hour, "seven")
	if len(got) != 4 || !strings.Contains(got[3], "six") {
		t.Fatal("the next day:", got)
	}
	n.Gap, n.PerDay = -1, -1
	say(0, "eight")
	if len(got) != 5 {
		t.Fatal("no limit:", got)
	}
}
