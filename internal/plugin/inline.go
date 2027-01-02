package plugin

import (
	"context"
	"os"
	"strconv"
	"strings"
	"time"

	"aisense/internal/compile"
	"aisense/internal/trace"
)

// Packets go to an intrusion prevention plugin only while its program says it
// is ready and takes what it is given. The kernel passes packets by a queue
// that nobody listens on, but not by one whose program is starting or hangs:
// that would stop the network. So the rule asks for the card to be in a set
// whose entries run out by themselves, and this keeps them there.

const (
	gateEvery = 2 * time.Second
	gateFor   = "10s"
	readyFor  = 12 * time.Second // without a word from the plugin for this long
	stuckFor  = 4                // looks at a queue that does not get shorter
)

var queueFile = "/proc/net/netfilter/nfnetlink_queue"

// queues gives how many packets wait in each queue.
func queues() map[int]int {
	out := map[int]int{}
	b, _ := os.ReadFile(queueFile)
	for _, l := range strings.Split(string(b), "\n") {
		if f := strings.Fields(l); len(f) > 2 {
			n, err1 := strconv.Atoi(f[0])
			waiting, err2 := strconv.Atoi(f[2])
			if err1 == nil && err2 == nil {
				out[n] = waiting
			}
		}
	}
	return out
}

type gate struct {
	last, still map[int]int
	open        bool
}

// stuck says whether a queue holds packets that are not being taken. A busy one
// goes up and down.
func (g *gate) stuck(now map[int]int) bool {
	if g.still == nil {
		g.still = map[int]int{}
	}
	stuck := false
	for q, n := range now {
		if n > 0 && n >= g.last[q] {
			g.still[q]++
		} else {
			g.still[q] = 0
		}
		stuck = stuck || g.still[q] >= stuckFor
	}
	g.last = now
	return stuck
}

// heard is the plugin saying that its program inspects packets.
func (m *Manager) heard(p *installed) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p.readyAt = time.Now()
}

// Gate keeps the way to the intrusion prevention open while it works.
func (m *Manager) Gate(ctx context.Context) {
	g := &gate{}
	t := time.NewTicker(gateEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			m.gateOnce(g)
		}
	}
}

func (m *Manager) gateOnce(g *gate) {
	var cards []string
	var ready bool
	for _, o := range m.Overlays() {
		if o.IPS {
			c, _ := m.eng.Live()
			cards = compile.InlineCards(c, o)
			break
		}
	}
	for _, p := range m.list() {
		m.mu.Lock()
		if p.Enabled && p.inline() {
			ready = time.Since(p.readyAt) < readyFor
		}
		m.mu.Unlock()
	}
	if len(cards) == 0 {
		g.open, g.last, g.still = false, nil, nil
		return
	}
	stuck := g.stuck(queues())
	open := ready && !stuck
	if open != g.open {
		if open {
			trace.Warnf("intrusion prevention inspects the traffic of %s", strings.Join(cards, ", "))
		} else {
			trace.Warnf("intrusion prevention does not answer: traffic of %s passes unchecked", strings.Join(cards, ", "))
		}
		g.open = open
	} else if !open {
		return // the entries run out by themselves
	}
	set := `element inet aisense ips_gate { "` + strings.Join(cards, `", "`) + `"`
	script := "destroy " + set + " }\n"
	if open {
		script += "add " + strings.ReplaceAll(set, `"`+", ", `" timeout `+gateFor+", ") + " timeout " + gateFor + " }\n"
	}
	if err := m.run(script, "nft", "-f", "-"); err != nil {
		trace.Detail("intrusion prevention: %v", err)
	}
}
