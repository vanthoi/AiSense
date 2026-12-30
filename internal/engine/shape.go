package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os/exec"
	"strings"
	"time"

	"aisense/internal/config"
	"aisense/internal/trace"
)

// Traffic of a WAN is queued by CAKE: what goes out on the card itself, what
// comes in on a helper card (ifb) that it is passed through.
const ifbPrefix = "as-"

type shape struct {
	dev, ifb string
	up, down int    // kbit/s
	frame    string // what a packet costs on the line
}

func shapes(c *config.Config) []shape {
	var out []shape
	for _, s := range c.Shaper {
		i := c.Iface(s.Interface)
		if i == nil || i.Disabled || s.Down == 0 && s.Up == 0 {
			continue
		}
		x := shape{dev: i.L3(), ifb: ifbPrefix + i.ID, up: int(s.Up * 1000), down: int(s.Down * 1000), frame: "ethernet"}
		if i.Mode == "pppoe" {
			x.frame = "overhead 46 mpu 84" // Ethernet and 8 bytes of PPPoE
		}
		out = append(out, x)
	}
	return out
}

// commands builds the queues of one WAN on a card that has none.
func (x shape) commands() [][]string {
	var l [][]string
	add := func(s string) { l = append(l, strings.Fields(s)) }
	if x.up > 0 {
		add(fmt.Sprintf("tc qdisc replace dev %s root cake bandwidth %dkbit diffserv3 dual-srchost nat %s", x.dev, x.up, x.frame))
	}
	if x.down > 0 {
		add("ip link add " + x.ifb + " type ifb")
		add("ip link set " + x.ifb + " up")
		add(fmt.Sprintf("tc qdisc replace dev %s root cake bandwidth %dkbit besteffort dual-dsthost nat wash ingress %s", x.ifb, x.down, x.frame))
		add("tc qdisc add dev " + x.dev + " handle ffff: ingress")
		add("tc filter add dev " + x.dev + " parent ffff: protocol all prio 1 matchall action mirred egress redirect dev " + x.ifb)
	}
	return l
}

func (e *Engine) unshape(dev, ifb string) {
	// Errors only say that there was nothing to remove.
	_ = e.run("", "tc", "qdisc", "del", "dev", dev, "root")
	_ = e.run("", "tc", "qdisc", "del", "dev", dev, "ingress")
	_ = e.run("", "ip", "link", "del", ifb)
}

// shape brings the queues in line with c. It is called again and again: a
// PPPoE connection that dials again comes back without them. e.mu is held.
func (e *Engine) shape(c *config.Config) {
	want := map[string]bool{}
	errs := []string{}
	for _, x := range shapes(c) {
		want[x.ifb] = true
		if _, err := e.card(x.dev); err != nil {
			continue // not connected now
		}
		sig := fmt.Sprint(x)
		if e.shaped[x.ifb].sig == sig && e.queued(x) {
			continue
		}
		if f, ok := e.shapeFailed[x.ifb]; ok && f.sig == sig && time.Since(f.at) < 5*time.Minute {
			errs = append(errs, f.why) // not over and over
			continue
		}
		e.unshape(x.dev, x.ifb)
		delete(e.shaped, x.ifb)
		var failed error
		for _, cmd := range x.commands() {
			if failed = e.run("", cmd[0], cmd[1:]...); failed != nil {
				break
			}
		}
		if failed != nil {
			e.unshape(x.dev, x.ifb) // half a queue would be worse than none
			why := x.dev + ": " + failed.Error()
			errs = append(errs, why)
			if e.shapeFailed == nil {
				e.shapeFailed = map[string]shapeFault{}
			}
			e.shapeFailed[x.ifb] = shapeFault{sig, why, time.Now()}
			continue
		}
		if e.shaped == nil {
			e.shaped = map[string]shapedDev{}
		}
		e.shaped[x.ifb] = shapedDev{x.dev, sig}
		delete(e.shapeFailed, x.ifb)
		trace.Detail("bandwidth of %s: %d kbit/s down, %d up", x.dev, x.down, x.up)
	}
	// What is no longer wanted, also from before a restart.
	for ifb, old := range e.shaped {
		if !want[ifb] {
			e.unshape(old.dev, ifb)
			delete(e.shaped, ifb)
		}
	}
	if !e.shapeChecked {
		e.shapeChecked = true
		cards, _ := net.Interfaces()
		for _, card := range cards {
			if strings.HasPrefix(card.Name, ifbPrefix) && !want[card.Name] {
				if i := c.Iface(strings.TrimPrefix(card.Name, ifbPrefix)); i != nil {
					e.unshape(i.L3(), card.Name)
				}
			}
		}
	}
	msg := strings.Join(errs, "; ")
	if msg != "" && msg != e.shapeErr {
		trace.Errorf("the bandwidth limits cannot be set: %s", msg)
	}
	e.shapeErr = msg
}

type shapedDev struct{ dev, sig string }

type shapeFault struct {
	sig, why string
	at       time.Time
}

// card and queues are replaced by tests.
func (e *Engine) card(name string) (*net.Interface, error) {
	if e.Card != nil {
		return nil, e.Card(name)
	}
	return net.InterfaceByName(name)
}

// queued reports whether the queues are still there.
func (e *Engine) queued(x shape) bool {
	if x.up > 0 && e.queueOf(x.dev).Kind != "cake" {
		return false
	}
	return x.down == 0 || e.queueOf(x.ifb).Kind == "cake"
}

type queue struct {
	Kind  string `json:"kind"`
	Root  bool   `json:"root"`
	Bytes uint64 `json:"bytes"`
	Drops uint64 `json:"drops"`
}

func readQueue(dev string) queue {
	ctx, end := context.WithTimeout(context.Background(), 5*time.Second)
	defer end()
	b, err := exec.CommandContext(ctx, "tc", "-s", "-j", "qdisc", "show", "dev", dev).Output()
	var l []queue
	if err != nil || json.Unmarshal(b, &l) != nil {
		return queue{}
	}
	for _, q := range l {
		if q.Root {
			return q
		}
	}
	return queue{}
}

func (e *Engine) queueOf(dev string) queue {
	if e.Queue != nil {
		return queue{Kind: e.Queue(dev)}
	}
	return readQueue(dev)
}

// ShapeState is what the queues of one WAN are doing.
type ShapeState struct {
	Interface string `json:"interface"`
	Up        bool   `json:"up"` // the queue for that direction is in place
	Down      bool   `json:"down"`
	UpDrops   uint64 `json:"up_drops"`
	DownDrops uint64 `json:"down_drops"`
}

// ShapeStatus reports the queues of the configuration in effect.
func (e *Engine) ShapeStatus() []ShapeState {
	c, _ := e.Live()
	out := []ShapeState{}
	for _, x := range shapes(c) {
		up, down := e.queueOf(x.dev), e.queueOf(x.ifb)
		out = append(out, ShapeState{Interface: strings.TrimPrefix(x.ifb, ifbPrefix),
			Up: x.up > 0 && up.Kind == "cake", Down: x.down > 0 && down.Kind == "cake", UpDrops: up.Drops, DownDrops: down.Drops})
	}
	return out
}
