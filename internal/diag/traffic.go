package diag

import (
	"net/netip"
	"slices"
	"sync"
	"time"

	"golang.org/x/sys/unix"
)

// flow is one connection: what each side has sent since it began.
type flow struct {
	a, b     netip.Addr // who began it, and who really answers (after a forward)
	sent     uint64     // by a
	received uint64     // by a
}

// Host is what one address sends and receives now, in bytes a second.
type Host struct {
	IP   string  `json:"ip"`
	Down float64 `json:"down"`
	Up   float64 `json:"up"`
}

func readFlows() (map[string]flow, error) {
	fd, err := unix.Socket(unix.AF_NETLINK, unix.SOCK_RAW|unix.SOCK_CLOEXEC, unix.NETLINK_NETFILTER)
	if err != nil {
		return nil, err
	}
	defer unix.Close(fd)
	unix.SetsockoptTimeval(fd, unix.SOL_SOCKET, unix.SO_RCVTIMEO, &unix.Timeval{Sec: 3})
	out := map[string]flow{}
	err = dump(fd, func(m []byte) {
		at := attrs(m[4:])
		orig, reply := parseTuple(at[1]), parseTuple(at[2])
		if !orig.src.IsValid() || !reply.src.IsValid() {
			return
		}
		f := flow{a: orig.src, b: reply.src}
		for k, into := range map[uint16]*uint64{9: &f.sent, 10: &f.received} {
			if c := attrs(at[k])[2]; len(c) == 8 {
				for _, x := range c {
					*into = *into<<8 | uint64(x)
				}
			}
		}
		out[string(at[1])] = f
	})
	return out, err
}

// rates turns two looks at the connections into a speed per address for which
// mine holds. A connection that is new counts in full.
func rates(before, now map[string]flow, seconds float64, mine func(netip.Addr) bool) []Host {
	sum := map[netip.Addr]*Host{}
	add := func(ip netip.Addr, down, up uint64) {
		if !mine(ip) || down+up == 0 {
			return
		}
		h := sum[ip]
		if h == nil {
			h = &Host{IP: ip.String()}
			sum[ip] = h
		}
		h.Down += float64(down) / seconds
		h.Up += float64(up) / seconds
	}
	for k, f := range now {
		old := before[k]
		if f.sent < old.sent || f.received < old.received {
			old = flow{} // another connection with the same addresses
		}
		s, r := f.sent-old.sent, f.received-old.received
		add(f.a, r, s)
		add(f.b, s, r)
	}
	out := []Host{}
	for _, h := range sum {
		out = append(out, *h)
	}
	slices.SortFunc(out, func(x, y Host) int {
		if d := y.Down + y.Up - x.Down - x.Up; d > 0 {
			return 1
		} else if d < 0 {
			return -1
		}
		return 0
	})
	return out
}

// Watch remembers the last looks, to tell speeds. Several pages may ask.
type Watch struct {
	mu         sync.Mutex
	prev, last map[string]flow
	at, then   time.Time
}

// Hosts gives the busiest addresses for which mine holds. The first call has
// nothing to compare with and returns none.
func (w *Watch) Hosts(mine func(netip.Addr) bool, limit int) ([]Host, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if now := time.Now(); now.Sub(w.at) >= 1500*time.Millisecond {
		l, err := readFlows()
		if err != nil {
			return nil, err
		}
		w.prev, w.then, w.last, w.at = w.last, w.at, l, now
	}
	if w.prev == nil || w.at.Sub(w.then) > 15*time.Second { // too old to say anything
		return []Host{}, nil
	}
	h := rates(w.prev, w.last, w.at.Sub(w.then).Seconds(), mine)
	return h[:min(len(h), limit)], nil
}
