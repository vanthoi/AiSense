package engine

import (
	"context"
	"testing"

	"aisense/internal/config"
)

func TestAliasNames(t *testing.T) {
	old := lookupHost
	defer func() { lookupHost = old }()
	lookupHost = func(context.Context, string) ([]string, error) {
		return []string{"203.0.113.7", "0.0.0.0", "127.0.0.1", config.BlockIP, "2001:db8::7"}, nil
	}
	c := &config.Config{Aliases: []config.Alias{{Name: "web", Type: "address", Values: []string{"10.0.0.1", "example.com"}}}}
	e := &Engine{paths: Paths{State: t.TempDir()}, running: c}
	if l := e.expand(c).Aliases[0].Values; len(l) != 1 {
		t.Fatal("before any look:", l)
	}
	if !e.LookNames(context.Background()) || e.LookNames(context.Background()) {
		t.Fatal("a change is reported once")
	}
	if l := e.expand(c).Aliases[0].Values; len(l) != 3 || l[1] != "2001:db8::7" || l[2] != "203.0.113.7" {
		t.Fatal(l)
	}
	if len(c.Aliases[0].Values) != 2 {
		t.Fatal("the configuration itself was changed")
	}
	again := &Engine{paths: e.paths} // after a restart
	if l := again.expand(c).Aliases[0].Values; len(l) != 3 {
		t.Fatal("not remembered:", l)
	}
}

func TestHostNames(t *testing.T) {
	for v, want := range map[string]bool{"example.com": true, "a.b.example.vn": true, "xn--bcher-kva.example": true, "10.0.0.300": false, "10.0.0.1": false, "printer": false, "a b.com": false, "x\";drop.com": false} {
		if config.IsHostName(v) != want {
			t.Error(v)
		}
	}
}
