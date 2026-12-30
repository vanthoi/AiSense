package web

import (
	"errors"
	"testing"
	"time"

	"aisense/internal/ups"
)

// A firewall switches off only when two readings in a row call for it.
func TestUPSDecision(t *testing.T) {
	var u upsState
	at := time.Now()
	look := func(text string, err error) (string, []string) {
		at = at.Add(10 * time.Second)
		return u.look(ups.Parse(text), err, at, 20, 0)
	}
	if why, e := look("ups.status: OL\nbattery.charge: 100", nil); why != "" || len(e) != 0 {
		t.Fatal(why, e)
	}
	if why, e := look("ups.status: OB\nbattery.charge: 80", nil); why != "" || len(e) != 1 {
		t.Fatal("power failed is told once:", why, e)
	}
	low := "ups.status: OB LB\nbattery.charge: 10"
	if why, _ := look(low, nil); why != "" {
		t.Fatal("one reading is not enough")
	}
	if why, _ := look("", errors.New("gone")); why != "" {
		t.Fatal("silence never shuts down")
	}
	if why, _ := look(low, nil); why != "" {
		t.Fatal("the count starts over after silence")
	}
	if why, _ := look(low, nil); why == "" {
		t.Fatal("no shutdown on a low battery")
	}
	if why, _ := look(low, nil); why != "" {
		t.Fatal("ordered twice")
	}
	if _, e := look("ups.status: OL", nil); len(e) != 1 || e[0] != "Power is back" {
		t.Fatal(e)
	}
}
