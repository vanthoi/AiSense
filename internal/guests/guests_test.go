package guests

import (
	"path/filepath"
	"testing"
	"time"
)

func TestWatch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "g.json")
	s := Open(path)
	now := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
	a := Seen{MAC: "AA:BB:CC:00:00:02", Name: "tv", IPs: []string{"192.168.1.2"}}
	b := Seen{MAC: "00:11:22:00:00:03", IPs: []string{"192.168.1.3"}}
	fresh, _, err := s.Watch(now, []Seen{a}, []string{"00:11:22:00:00:09", "ff:ff:ff:ff:ff:ff"}, true, 30)
	if err != nil || len(fresh) != 0 || len(s.List()) != 2 {
		t.Fatalf("what is there at the start is of the house: %v %v %v", fresh, s.List(), err)
	}
	fresh, changed, _ := s.Watch(now.Add(time.Hour), []Seen{a, b}, nil, true, 30)
	if len(fresh) != 1 || !changed || fresh[0].Status != Guest {
		t.Fatalf("%v %v", fresh, changed)
	}
	if g, ips, _ := s.Members(); len(g) != 1 || len(ips) != 1 {
		t.Fatal(g, ips)
	}
	if err := s.Set(b.MAC, Blocked, nil); err != nil {
		t.Fatal(err)
	}
	if _, _, bl := Open(path).Members(); len(bl) != 1 {
		t.Fatal("not kept")
	}
	s.Set(b.MAC, Guest, nil)
	// A guest long gone is forgotten, one of the house never.
	_, changed, _ = s.Watch(now.AddDate(0, 0, 60), nil, nil, true, 30)
	if !changed || len(s.List()) != 2 {
		t.Fatal(s.List())
	}
	// While it is off nothing is new.
	s.Stop()
	if fresh, _, _ := s.Watch(now.AddDate(0, 0, 61), []Seen{b}, nil, true, 0); len(fresh) != 0 {
		t.Fatal(fresh)
	}
	if !(Device{MAC: "da:00:00:00:00:01"}).Random() || (Device{MAC: "00:11:22:00:00:03"}).Random() {
		t.Error("random")
	}
}
