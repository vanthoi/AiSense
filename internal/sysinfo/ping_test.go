package sysinfo

import (
	"context"
	"errors"
	"os"
	"testing"
)

// Needs a raw socket: run it as root, or in "unshare -Urn" with lo up.
func TestPing(t *testing.T) {
	err := ping(context.Background(), "127.0.0.1")
	if errors.Is(err, os.ErrPermission) {
		t.Skip("no right to send ICMP")
	}
	if err != nil {
		t.Fatal("this machine does not answer itself:", err)
	}
}
