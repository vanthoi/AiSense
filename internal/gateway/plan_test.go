package gateway

import (
	"net/netip"
	"testing"
	"time"

	"aisense/internal/config"
)

func two() *config.Config {
	return &config.Config{Interfaces: []config.Interface{{ID: "wan2", Device: "wan2", Type: "wan"}, {ID: "wan", Device: "wan0", Type: "wan"}, {ID: "lan", Device: "lan0", Type: "lan"}}}
}

func ways(up1, up2 bool) map[string]way {
	return map[string]way{"wan": {hop: hop{"10.0.0.1", "wan0", 1}, has: true, up: up1}, "wan2": {hop: hop{"", "pppoe2", 1}, has: true, up: up2}}
}

func TestPlan(t *testing.T) {
	const w1, w2 = "via 10.0.0.1 dev wan0 onlink", "dev pppoe2"
	c := two()
	c.Routing.Groups = []config.GatewayGroup{{ID: "gw1", Name: "both", Members: []config.GroupMember{{WAN: "wan", Tier: 1, Weight: 3}, {WAN: "wan2", Tier: 1}}}, {ID: "gw2", Name: "second", Members: []config.GroupMember{{WAN: "wan2", Tier: 1}, {WAN: "wan", Tier: 2}}}}
	for _, x := range []struct {
		name, def       string
		up1, up2        bool
		main, one, both string
		second          string
	}{
		{"both work", "", true, true, w1, w1, "nexthop " + w1 + " weight 3 nexthop " + w2 + " weight 1", w2},
		{"first is down", "", false, true, w2, "", w2, w2},
		{"second is down", "gw2", true, false, w1, w1, w1, w1},
		{"group is the default", "gw2", true, true, w2, w1, "nexthop " + w1 + " weight 3 nexthop " + w2 + " weight 1", w2},
		{"none answers", "", false, false, w1, "", "", ""},
		{"none answers, group", "gw2", false, false, w2, "", "", ""},
		{"only that one, even if down", "wan", false, true, w1, "", w2, w2},
	} {
		c.Routing.Default = x.def
		p := makePlan(c, false, ways(x.up1, x.up2), map[string][]netip.Addr{"wan": {netip.MustParseAddr("10.0.0.2")}})
		if p.tables[100] != x.main || p.tables[101] != x.one || p.tables[133] != x.both || p.tables[134] != x.second {
			t.Errorf("%s: %v", x.name, p.tables)
		}
		if p.rules[1200] != "from 10.0.0.2 lookup 101" || p.rules[1133] != "fwmark 0x210000/0x7f0000 lookup 133" {
			t.Errorf("rules %v", p.rules)
		}
	}
	w := ways(true, true)
	x := w["wan"]
	x.has, c.Routing.Default = false, "wan"
	w["wan"] = x
	if p := makePlan(c, false, w, nil); p.tables[100] != nowhere {
		t.Errorf("another WAN is used although only one may be: %v", p.tables)
	}
}

func TestOneWANChangesNothing(t *testing.T) {
	c := two()
	c.Interfaces = c.Interfaces[1:]
	if p := makePlan(c, false, ways(true, true), nil); len(p.tables)+len(p.rules)+len(p.static) != 0 {
		t.Errorf("%+v", p)
	}
	c.Routing.Static = []config.StaticRoute{{ID: "a", Network: "10.9.0.0/16", Via: "192.168.1.9"}, {ID: "b", Network: "10.8.0.1", Via: "wan"}, {ID: "c", Network: "10.7.0.0/16", Via: "192.168.1.9", Disabled: true}}
	if p := makePlan(c, false, ways(true, true), nil); len(p.static) != 2 || p.static["10.9.0.0/16"] != "via 192.168.1.9" || p.static["10.8.0.1"] != "via 10.0.0.1 dev wan0 onlink" || len(p.rules) != 0 {
		t.Errorf("%+v", p)
	}
}

func TestAnswers(t *testing.T) {
	now := time.Now()
	h := config.Health{Loss: 30, Delay: 100}
	ago := func(s int) time.Time { return now.Add(-time.Duration(s) * time.Second) }
	for _, x := range []struct {
		name        string
		known, up   bool
		start, last time.Time
		loss        int
		delay       time.Duration
		want        bool
	}{
		{"just begun", false, false, ago(3), time.Time{}, 0, 0, true},
		{"never an answer", true, true, ago(7), time.Time{}, 100, 0, false},
		{"fine", true, true, ago(99), ago(1), 10, 20 * time.Millisecond, true},
		{"silent", true, true, ago(99), ago(7), 10, 0, false},
		{"too much loss", true, true, ago(99), ago(1), 31, 0, false},
		{"not better enough", true, false, ago(99), ago(1), 25, 0, false},
		{"better", true, false, ago(99), ago(1), 20, 0, true},
		{"slow", true, true, ago(99), ago(1), 0, 101 * time.Millisecond, false},
		{"cable is back, no answer yet", true, false, ago(1), ago(60), 0, 0, false},
	} {
		l := &line{known: x.known, up: x.up, start: x.start}
		if got, why := l.answers(h, now, x.last, x.loss, x.delay); got != x.want {
			t.Errorf("%s: %v %s", x.name, got, why)
		}
	}
}

func TestQuality(t *testing.T) {
	now := time.Now()
	h := &history{}
	for k := range 40 {
		h.add(ping{sent: now.Add(time.Duration(k-40) * time.Second), seq: uint16(k)})
	}
	for k := 25; k < 40; k++ {
		h.answer(uint16(k), now.Add(time.Duration(k-40)*time.Second+10*time.Millisecond))
	}
	if loss, delay := h.quality(now); loss != 50 || delay != 10*time.Millisecond || len(h.pings) != window {
		t.Errorf("loss %d delay %v pings %d", loss, delay, len(h.pings))
	}
}
