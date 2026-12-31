package web

// Both machines of a pair ask each other every few seconds how they are, see
// hapair.go. A machine with fewer working WANs than the other gives way, and
// the one standing by takes note of the addresses the one in charge has given
// out.

import (
	"context"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"aisense/internal/compile"
	"aisense/internal/config"
	"aisense/internal/trace"
)

// PeerState is how a machine of a pair says it is.
type PeerState struct {
	WANs        int    `json:"wans"` // with a signal
	Master      bool   `json:"master"`
	Maintenance bool   `json:"maintenance"`
	Leases      string `json:"leases,omitempty"`
}

const maxLeases = 512 << 10

// carrier says whether a network device has a signal.
var carrier = func(dev string) bool {
	b, err := os.ReadFile("/sys/class/net/" + dev + "/carrier")
	return err == nil && strings.TrimSpace(string(b)) == "1"
}

// liveWANs counts the WANs whose card has a signal, and all that are in use.
// The card, not the connection on it: the one standing by does not dial.
func liveWANs(c *config.Config) (live, all int) {
	for _, i := range c.WANs() {
		if i.Disabled {
			continue
		}
		all++
		if carrier(i.Device) {
			live++
		}
	}
	return
}

// haAnswer tells the other machine of the pair how this one is.
func (s *Server) haAnswer(r *http.Request) (any, error) {
	c, err := s.Eng.Confirmed()
	if err != nil {
		return nil, err
	}
	if !c.HA.Enabled || clientIP(r) != c.HA.Peer || !isPeer(r.TLS, c) {
		return nil, httpError{403, "only the other machine of this pair may ask this"}
	}
	live, _ := liveWANs(c)
	st := PeerState{WANs: live, Master: compile.InCharge(), Maintenance: s.Eng.Maintenance()}
	if st.Master && r.URL.Query().Get("leases") != "" {
		if b, err := os.ReadFile(s.LeaseFile); err == nil && len(b) <= maxLeases {
			st.Leases = string(b)
		}
	}
	return st, nil
}

func (s *Server) askPeer(ctx context.Context, c *config.Config) (st PeerState, err error) {
	client, err := s.peerClient(c, 5*time.Second)
	if err != nil {
		return st, err
	}
	url := s.peerURL(c) + "peer"
	if !compile.InCharge() {
		url += "?leases=1"
	}
	err = call(ctx, client, "GET", url, nil, &st)
	return st, err
}

// givingWay decides from the WANs of both whether this machine should hold
// back. It waits a little before it does, and longer before it comes back, so a
// loose cable does not move the addresses to and fro.
type givingWay struct {
	lost  bool
	since time.Time // when the other view began to hold
}

const (
	loseAfter   = 6 * time.Second
	returnAfter = 30 * time.Second
)

func (g *givingWay) see(now time.Time, live, all int, peer *PeerState) bool {
	worse := g.lost
	switch {
	case live == all:
		worse = false
	case peer != nil:
		worse = live < peer.WANs
	}
	if worse == g.lost {
		g.since = time.Time{}
		return g.lost
	}
	if g.since.IsZero() {
		g.since = now
	}
	wait := returnAfter
	if worse {
		wait = loseAfter
	}
	if now.Sub(g.since) >= wait {
		g.lost, g.since = worse, time.Time{}
	}
	return g.lost
}

func (s *Server) watchPeer(ctx context.Context) {
	var way givingWay
	tick := time.NewTicker(3 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		c, err := s.Eng.Confirmed()
		if err != nil || !c.HA.Enabled {
			way = givingWay{}
			continue
		}
		var peer *PeerState
		st, err := s.askPeer(ctx, c)
		if err != nil {
			trace.Detail("high availability: asking the other machine: %v", err)
		} else {
			peer = &st
			if !compile.InCharge() && st.Master && slices.ContainsFunc(c.Interfaces, func(i config.Interface) bool { return i.DHCP.Enabled }) {
				if err := s.Eng.KeepPeerLeases(st.Leases); err != nil {
					trace.Errorf("High availability: keeping the other machine's DHCP leases: %v", err)
				}
			}
			s.pair.mu.Lock()
			s.pair.peer, s.pair.seen = st, time.Now()
			s.pair.peer.Leases = ""
			s.pair.mu.Unlock()
		}
		live, all := liveWANs(c)
		s.Eng.SetWANLost(way.see(time.Now(), live, all, peer))
	}
}
