package engine

import (
	"testing"
	"time"

	"aisense/internal/config"
	"aisense/internal/wg"
)

func TestWireGuardChanges(t *testing.T) {
	now := time.Now()
	c := &config.Config{}
	c.VPN.Sites = []config.Site{{Name: "shop", PublicKey: "k1"}, {Name: "off", PublicKey: "k2", Disabled: true}}
	seen := map[string]wg.Status{"k1": {Handshake: now.Add(-time.Minute), Endpoint: "203.0.113.9:51820"}, "k2": {Handshake: now}}
	up, lines := wgChanges(nil, c, seen, now)
	if len(lines) != 1 || lines[0] != `site "shop" connected from 203.0.113.9:51820` {
		t.Fatal(lines)
	}
	if up, lines = wgChanges(up, c, seen, now); len(lines) != 0 {
		t.Fatal("said twice:", lines)
	}
	up, lines = wgChanges(up, c, seen, now.Add(5*time.Minute))
	if len(up) != 0 || len(lines) != 1 || lines[0] != `site "shop" disconnected` {
		t.Fatal(up, lines)
	}
}
