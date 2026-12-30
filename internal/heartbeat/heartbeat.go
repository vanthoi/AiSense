// Package heartbeat tells systemd that a service still works. Without a beat
// for WatchdogSec systemd restarts it, which also helps when the program hangs
// instead of ending.
package heartbeat

import (
	"context"
	"net"
	"os"
	"strconv"
	"time"
)

// Run beats several times per interval as long as alive returns true. It does
// nothing when systemd does not ask for a heartbeat.
func Run(ctx context.Context, alive func() bool) {
	us, _ := strconv.Atoi(os.Getenv("WATCHDOG_USEC"))
	socket := os.Getenv("NOTIFY_SOCKET")
	if us <= 0 || socket == "" {
		return
	}
	for t := time.NewTicker(time.Duration(us) * time.Microsecond / 6); ; {
		if alive() {
			if c, err := net.Dial("unixgram", socket); err == nil {
				c.Write([]byte("WATCHDOG=1"))
				c.Close()
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
