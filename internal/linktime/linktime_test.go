package linktime

import (
	"path/filepath"
	"testing"
	"time"
)

func TestTimes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "l.json")
	at := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	k := Open(path, "boot1")
	note := func(k *Tracker, up bool, changes uint64) View {
		at = at.Add(time.Minute)
		k.Note(map[string]Seen{"wan": {up, changes}}, at, false)
		return k.View(at)["wan"]
	}
	if v := note(k, true, 1); !v.Up || !v.AtLeast {
		t.Fatalf("%+v", v)
	}
	if v := note(k, true, 1); v.For != 60 {
		t.Fatalf("%+v", v)
	}
	note(k, false, 2)
	if v := note(k, false, 2); v.Up || v.For != 60 || v.AtLeast {
		t.Fatalf("down: %+v", v)
	}
	if v := note(k, true, 3); !v.Up || v.For != 0 {
		t.Fatalf("back: %+v", v)
	}
	// The service restarted: the same run of the machine keeps what it knew.
	k = Open(path, "boot1")
	if v := note(k, true, 3); v.For != 60 {
		t.Fatalf("after a restart of the service: %+v", v)
	}
	if v := note(k, true, 5); v.For != 0 {
		t.Fatalf("a short cut between two looks: %+v", v)
	}
	if v := Open(path, "boot2").View(at); len(v) != 0 {
		t.Fatal("a new run of the machine starts again")
	}
}
