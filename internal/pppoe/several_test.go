package pppoe

import (
	"context"
	"slices"
	"sync"
	"testing"
	"time"
)

func TestReloadTouchesOnlyWhatChanged(t *testing.T) {
	var mu sync.Mutex
	var log []string
	say := func(s string) { mu.Lock(); log = append(log, s); mu.Unlock() }
	cur := []Config{{Name: "pppoe0", User: "a"}, {Name: "pppoe2", User: "b"}}
	ctx, cancel := context.WithCancel(context.Background())
	again, end := make(chan struct{}), make(chan error)
	go func() {
		end <- runAll(ctx, func() ([]Config, error) { mu.Lock(); defer mu.Unlock(); return cur, nil }, again,
			func(ctx context.Context, c Config) {
				say("+" + c.Name + c.User)
				<-ctx.Done()
				say("-" + c.Name + c.User)
			})
	}()
	expect := func(want ...string) {
		t.Helper()
		slices.Sort(want)
		for range 100 {
			mu.Lock()
			got := slices.Sorted(slices.Values(log))
			mu.Unlock()
			if slices.Equal(got, want) {
				mu.Lock()
				log = nil
				mu.Unlock()
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("got %v, want %v", log, want)
	}
	expect("+pppoe0a", "+pppoe2b")
	mu.Lock()
	cur = []Config{{Name: "pppoe0", User: "a"}, {Name: "pppoe2", User: "c"}, {Name: "pppoe3"}}
	mu.Unlock()
	again <- struct{}{}
	expect("-pppoe2b", "+pppoe2c", "+pppoe3")
	mu.Lock()
	cur = cur[:1]
	mu.Unlock()
	again <- struct{}{}
	expect("-pppoe2c", "-pppoe3")
	cancel()
	if <-end != nil {
		t.Fatal("error at the end")
	}
	expect("-pppoe0a")
}

func TestParseOneOrSeveral(t *testing.T) {
	for in, n := range map[string]int{`{"name":"pppoe0"}`: 1, ` [{"name":"pppoe0"},{"name":"pppoe2"}]`: 2} {
		if l, err := Parse([]byte(in)); err != nil || len(l) != n || l[0].Name != "pppoe0" {
			t.Errorf("%s: %v %v", in, l, err)
		}
	}
}
