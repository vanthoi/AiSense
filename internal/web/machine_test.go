package web

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMachineTrouble(t *testing.T) {
	m, k, f, u := mounts, kernelSays, full, failedUnits
	defer func() { mounts, kernelSays, full, failedUnits = m, k, f, u }()
	mounts = filepath.Join(t.TempDir(), "mounts")
	rebootRequired = t.TempDir() + "/none"
	kernelSays = func(string) string { return "" }
	full = func(string) int { return 20 }
	failedUnits = func() []byte { return []byte("run-r1.service loaded failed failed x\n") }
	os.WriteFile(mounts, []byte("22 1 8:2 / / ro,relatime shared:1 - ext4 /dev/sda2 rw,errors=remount-ro\n"), 0o600)
	s := &Server{}
	look := func() string { s.lookAtMachine(); return strings.Join(s.machineTrouble(), "\n") }
	if l := look(); l != "" {
		t.Error("a healthy machine:", l)
	}
	os.WriteFile(mounts, []byte("22 1 8:2 / / rw,relatime shared:1 - ext4 /dev/sda2 ro,errors=remount-ro\n"), 0o600)
	kernelSays = func(p string) string {
		if p == diskErrors {
			return "blk_update_request: I/O error, dev sda, sector 5."
		}
		return ""
	}
	full = func(d string) int { return map[string]int{"/": 95, "/boot": 99}[d] }
	failedUnits = func() []byte { return []byte("chrony.service loaded failed failed NTP\n") }
	l := look()
	for _, want := range []string{"can only be read", "sector 5. Save", "disk is 95%", "boot partition is 99%", "chrony.service"} {
		if !strings.Contains(l, want) {
			t.Error("not told:", want, l)
		}
	}
}
