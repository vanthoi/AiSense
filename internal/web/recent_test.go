package web

import (
	"testing"
	"time"
)

func TestRecentTraffic(t *testing.T) {
	var r recentTraffic
	at := time.Unix(1000, 0)
	r.add(at, map[string][2]uint64{"ppp0": {100, 10}})
	if len(r.get()) != 0 {
		t.Fatal("one reading is not a speed")
	}
	r.add(at.Add(2*time.Second), map[string][2]uint64{"ppp0": {2100, 210}})
	if got := r.get(); len(got) != 1 || got[0][1] != 1000 || got[0][2] != 100 {
		t.Fatal(got)
	}
	r.add(at.Add(4*time.Second), map[string][2]uint64{"ppp0": {5, 5}}) // made anew
	if len(r.get()) != 1 {
		t.Fatal("counters that start again are not a speed")
	}
	for i := range 200 {
		r.add(at.Add(time.Duration(i+3)*3*time.Second), map[string][2]uint64{"ppp0": {uint64(10 * i), uint64(10 * i)}})
	}
	if n := len(r.get()); n != recentKept {
		t.Fatal("kept", n)
	}
}
