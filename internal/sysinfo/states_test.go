package sysinfo

import "testing"

func TestAutoStates(t *testing.T) {
	for mem, want := range map[uint64]int{0: 0, 256 << 20: 65536, 1 << 30: 130000, 4 << 30: 520000, 7734870016: 940000, 64 << 30: 2000000} {
		if got := AutoStates(mem); got != want {
			t.Errorf("%d: %d, want %d", mem, got, want)
		}
	}
}
