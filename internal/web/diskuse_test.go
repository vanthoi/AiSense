package web

import "testing"

func TestSplitDisk(t *testing.T) {
	p := splitDisk("4\t/swap.img\n2\t/usr/lib/modules\n1\t/usr/src\n5\t/usr\nrubbish\n", 20<<10)
	got, sum := map[string]int64{}, int64(0)
	for _, x := range p {
		got[x.ID] = x.Bytes >> 10
		sum += x.Bytes >> 10
	}
	if got["swap"] != 4 || got["kernel"] != 3 || got["system"] != 5 || got["other"] != 8 || sum != 20 {
		t.Error(got)
	}
}
