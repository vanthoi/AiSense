package ai

import (
	"context"
	"strings"
	"testing"
	"time"
)

// Private data is looked up only after a yes, which holds for the conversation.
func TestPrivateNeedsPermission(t *testing.T) {
	looked := 0
	a := &Assistant{provider: Claude, chosen: map[string]string{}, Facts: func(string) (any, error) { looked++; return "machine-1", nil }}
	answer := func(yes bool) {
		for i := 0; i < 500; i++ {
			if q := a.View().Ask; q != nil {
				if err := a.Answer("other", yes); err == nil {
					t.Error("an answer to another question was taken")
				}
				if err := a.Answer(q.ID, yes); err != nil {
					t.Error(err)
				}
				return
			}
			time.Sleep(time.Millisecond)
		}
		t.Error("nothing was asked")
	}
	ctx := context.Background()
	go answer(false)
	if _, err := a.use1(ctx, "get_devices", nil); err == nil || looked != 0 {
		t.Fatal("sent without permission")
	}
	if _, err := a.use1(ctx, "get_devices", nil); err == nil || looked != 0 {
		t.Fatal("a no holds for the whole question")
	}
	a.refused = nil // the next question
	go answer(true)
	if out, err := a.use1(ctx, "get_devices", nil); err != nil || !strings.Contains(out, "machine-1") {
		t.Fatal(out, err)
	}
	// Related data and later questions come without asking again.
	done, cancel := context.WithCancel(ctx)
	cancel()
	a.refused = nil
	if _, err := a.use1(done, "get_traffic", nil); err != nil || looked != 2 {
		t.Fatal("asked again for related data")
	}
	// The other part is asked for on its own.
	if _, err := a.use1(done, "get_vpn", nil); err == nil || looked != 2 {
		t.Fatal("one yes covered another part")
	}
	// What is not about people needs no question.
	if _, err := a.use1(done, "get_gateways", nil); err != nil {
		t.Fatal(err)
	}
	a.start()
	if a.granted != nil {
		t.Fatal("a new conversation starts without permission")
	}
	for name := range private {
		found := false
		for _, x := range toolList() {
			found = found || x.name == name
		}
		if !found {
			t.Error("no such tool: " + name)
		}
	}
}
