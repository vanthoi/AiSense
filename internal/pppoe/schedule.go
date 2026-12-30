package pppoe

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"strconv"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

// Reset says when to hang up and connect again although all is well: some
// providers do it themselves after a day, at a worse moment.
type Reset struct {
	Every string `json:"every"` // daily | weekly | monthly
	At    string `json:"at"`    // 04:00
	Day   int    `json:"day,omitempty"`
}

// Next returns the first such moment after now, or the zero time.
func (r Reset) Next(now time.Time) time.Time {
	at, err := time.Parse("15:04", r.At)
	if err != nil {
		return time.Time{}
	}
	for d := 0; d < 63; d++ {
		t := time.Date(now.Year(), now.Month(), now.Day()+d, at.Hour(), at.Minute(), 0, 0, now.Location())
		if t.After(now) && (r.Every == "daily" || r.Every == "weekly" && int(t.Weekday()) == r.Day || r.Every == "monthly" && t.Day() == r.Day) {
			return t
		}
	}
	return time.Time{}
}

// WaitAddr is the address of the device while it waits for traffic (RFC 7600
// sets it aside for such uses).
var WaitAddr = netip.MustParseAddr("192.0.0.8")

var errIdle = errors.New("no traffic")

const (
	pppiocsflags  = 0x40047459
	pppiocgidle   = 0x8010743f
	scLoopTraffic = 0x200
)

// silent returns how long nothing has been sent. What comes in does not count:
// scans from the Internet never stop.
func silent(unit int) time.Duration {
	var t [2]int64 // sent, received: seconds
	if _, _, e := unix.Syscall(unix.SYS_IOCTL, uintptr(unit), pppiocgidle, uintptr(unsafe.Pointer(&t))); e != 0 {
		return 0
	}
	return time.Duration(t[0]) * time.Second
}

// await keeps a device without a connection, and returns when something is
// sent through it.
func await(ctx context.Context, cfg Config) error {
	fd, err := openPPP()
	if err != nil {
		return err
	}
	defer unix.Close(fd)
	n, flags := int32(-1), int32(scLoopTraffic) // packets come to this program
	if err := ioctl(fd, pppiocnewunit, &n); err != nil {
		return fmt.Errorf("creating the PPP device: %w", err)
	}
	if err := ioctl(fd, pppiocsflags, &flags); err != nil {
		return fmt.Errorf("PPPIOCSFLAGS: %w", err)
	}
	for _, a := range [][]string{{"link", "set", "ppp" + strconv.Itoa(int(n)), "name", cfg.Name},
		{"link", "set", cfg.Name, "mtu", strconv.Itoa(min(cfg.MTU, stdMTU)), "up"},
		{"addr", "add", WaitAddr.String(), "dev", cfg.Name},
		cfg.route()} {
		if err := ip(a...); err != nil {
			return err
		}
	}
	cfg.logf("PPPoE: waiting for traffic before connecting")
	buf := make([]byte, 2048)
	for ctx.Err() == nil {
		ready, err := poll(fd)
		if err != nil {
			return err
		}
		if !ready[fd] {
			continue
		}
		// Only IPv4 counts: systemd-networkd looks for IPv6 routers all the time.
		if k, err := unix.Read(fd, buf); err == nil && k > 2 && buf[0] == 0 && buf[1] == 0x21 {
			return nil
		}
	}
	return ctx.Err()
}
