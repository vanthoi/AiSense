package plugin

import "testing"

func TestStuckQueue(t *testing.T) {
	g := &gate{}
	for _, n := range []int{3, 9, 2, 40, 12, 0, 5, 1} { // busy, but taken
		if g.stuck(map[int]int{0: n}) {
			t.Fatal("a busy queue is not stuck")
		}
	}
	stuck := false
	for range stuckFor + 1 {
		stuck = g.stuck(map[int]int{0: 7, 1: 0})
	}
	if !stuck {
		t.Fatal("a queue nobody takes from")
	}
	if g.stuck(map[int]int{0: 0}) {
		t.Fatal("emptied again")
	}
}
