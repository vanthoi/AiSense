package heartbeat

import (
	"context"
	"net"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestBeatsOnlyWhileAlive(t *testing.T) {
	f := filepath.Join(t.TempDir(), "s")
	l, err := net.ListenPacket("unixgram", f)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	t.Setenv("NOTIFY_SOCKET", f)
	t.Setenv("WATCHDOG_USEC", "120000")
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	var alive atomic.Bool
	alive.Store(true)
	go Run(ctx, alive.Load)
	b := make([]byte, 64)
	l.SetReadDeadline(time.Now().Add(2 * time.Second))
	if n, _, err := l.ReadFrom(b); err != nil || string(b[:n]) != "WATCHDOG=1" {
		t.Fatal(string(b[:n]), err)
	}
	alive.Store(false)
	time.Sleep(60 * time.Millisecond)
	for l.SetReadDeadline(time.Now().Add(time.Millisecond)); ; {
		if _, _, err := l.ReadFrom(b); err != nil {
			break
		}
	}
	l.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
	if _, _, err := l.ReadFrom(b); err == nil {
		t.Error("a hanging service must stop beating")
	}
}
