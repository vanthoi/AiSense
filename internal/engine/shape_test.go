package engine

import (
	"errors"
	"strings"
	"testing"

	"aisense/internal/config"
)

func TestShape(t *testing.T) {
	var ran []string
	queued, broken := map[string]string{}, ""
	e := &Engine{run: func(_ string, name string, args ...string) error {
		s := name + " " + strings.Join(args, " ")
		ran = append(ran, s)
		if broken != "" && strings.Contains(s, broken) {
			return errors.New("no")
		}
		if f := strings.Fields(s); strings.HasPrefix(s, "tc qdisc replace") {
			queued[f[4]] = "cake"
		}
		return nil
	}}
	e.Card = func(string) error { return nil }
	e.Queue = func(dev string) string { return queued[dev] }
	c := config.Default([]config.Interface{{ID: "wan", Name: "WAN", Device: "wan0", Type: "wan", Mode: "pppoe"}})
	c.Shaper = []config.Shaping{{Interface: "wan", Down: 300, Up: 0.5}}
	e.shape(c)
	all := strings.Join(ran, "\n")
	for _, w := range []string{"dev ppp", "root cake bandwidth 500kbit diffserv3 dual-srchost nat overhead 46", "ip link add as-wan type ifb", "bandwidth 300000kbit", "redirect dev as-wan"} {
		if !strings.Contains(all, w) {
			t.Error("missing", w, "in", all)
		}
	}
	ran = nil
	if e.shape(c); len(ran) != 0 {
		t.Error("built again:", ran)
	}
	clear(queued) // the connection dialled again
	if e.shape(c); len(ran) == 0 {
		t.Error("not built again")
	}
	ran, broken = nil, "mirred"
	clear(queued)
	if e.shape(c); e.shapeErr == "" || !strings.HasSuffix(strings.Join(ran, "\n"), "ip link del as-wan") || len(e.shaped) != 0 {
		t.Error("half a queue is left:", ran, e.shapeErr)
	}
	ran = nil
	if e.shape(c); len(ran) != 0 || e.shapeErr == "" {
		t.Error("tried again at once:", ran)
	}
	broken, e.shapeFailed = "", nil
	e.shape(c)
	ran, c.Shaper = nil, nil
	if e.shape(c); !strings.Contains(strings.Join(ran, "\n"), "ip link del as-wan") || e.shapeErr != "" {
		t.Error("not removed:", ran)
	}
}
