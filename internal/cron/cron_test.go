package cron

import (
	"context"
	"errors"
	"testing"
	"time"

	"aisense/internal/config"
)

func TestDue(t *testing.T) {
	r, gate := New(), make(chan bool)
	r.Exec = func(_ context.Context, id, _ string) ([]byte, error) {
		<-gate
		if id == "b" {
			return []byte("broken"), errors.New("exit status 1")
		}
		return []byte("done"), nil
	}
	jobs := []config.CronJob{{ID: "a", When: "* * * * *", Command: "x"}, {ID: "b", When: "* * * * *", Command: "x"},
		{ID: "off", When: "* * * * *", Command: "x", Disabled: true}, {ID: "later", When: "0 0 1 1 *", Command: "x"}}
	r.Due(context.Background(), jobs, time.Date(2026, 5, 5, 5, 5, 0, 0, time.UTC))
	if len(r.Runs()) != 2 || r.Start(context.Background(), jobs[0]) {
		t.Fatal(r.Runs())
	}
	gate <- true
	gate <- true
	for range 100 {
		x := r.Runs()
		if !x["a"].Running && !x["b"].Running {
			if !x["a"].OK || x["b"].OK || x["b"].Output != "broken\nexit status 1" {
				t.Error(x)
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Error("still running")
}
