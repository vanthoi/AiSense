package sysinfo

import "testing"

func TestSwapFiles(t *testing.T) {
	if n := swapFiles("Filename Type Size Used Priority\n/swap.img file 4096 0 -1\n/dev/sda2 partition 100 0 -2"); n != 4096*1024 {
		t.Fatal(n)
	}
}
