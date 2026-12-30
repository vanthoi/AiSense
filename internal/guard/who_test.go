package guard

import (
	"testing"

	"aisense/internal/engine"
)

func TestNoteWho(t *testing.T) {
	m := &Monitor{minutes: []Minute{{}}}
	old := engine.Ban{IP: "203.0.113.1", Reason: "Tried many logins"}
	m.note([]engine.Ban{old})
	m.note([]engine.Ban{old, {IP: "203.0.113.2", Reason: "Tried many closed ports"}, {IP: "203.0.113.3", Reason: "Blocked by hand"}})
	m.note([]engine.Ban{old, {IP: "203.0.113.2", Reason: "Tried many closed ports"}})
	if w := m.minutes[0].Who; len(w) != 1 || w[0].IP != "203.0.113.2" {
		t.Error(w)
	}
}
