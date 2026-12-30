package engine

import (
	"os"
	"slices"
	"strings"
	"testing"

	"aisense/internal/config"
)

// A cloned MAC must be applied after PPPoE hangs up, and taken away again when
// the change is undone.
func TestCloneMAC(t *testing.T) {
	e, r, p := start(t)
	own, clone := "00:0c:29:00:00:01", "a4:12:42:00:00:09"
	cur := own
	e.CardMAC = func(dev string) string {
		if dev == "wan0" {
			return cur
		}
		return ""
	}
	set := func(f func(w *config.Interface)) {
		t.Helper()
		s := e.Snapshot()
		c := s.Draft.Clone()
		f(c.Iface("wan"))
		if err := e.SetDraft(c, s.Rev); err != nil {
			t.Fatal(err)
		}
		r.calls = nil
		if err := e.Apply(); err != nil {
			t.Fatal(err)
		}
	}
	e.running.Iface("wan").MAC, e.draft.Iface("wan").MAC = own, own
	set(func(w *config.Interface) {
		w.Mode, w.CloneMAC = "pppoe", strings.ToUpper(clone)
		w.PPPoE = config.PPPoE{User: "u", Password: "p"}
	})
	at := -1
	for _, want := range []string{"systemctl stop aisense-pppoe", "ip link set dev wan0 address " + clone, "systemctl restart aisense-pppoe"} {
		i := slices.Index(r.calls, want)
		if i <= at {
			t.Fatalf("%q missing or out of order in %q", want, r.calls)
		}
		at = i
	}
	if b, _ := os.ReadFile(p.Netplan); !strings.Contains(string(b), "macaddress: \""+clone+"\"") {
		t.Errorf("netplan: %s", b)
	}
	cur, r.calls = clone, nil
	if err := e.Rollback(); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(r.calls, "ip link set dev wan0 address "+own) {
		t.Errorf("own MAC not restored: %q", r.calls)
	}
}
