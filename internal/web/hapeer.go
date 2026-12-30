package web

// Both machines of a pair ask each other every few seconds how they are. A
// machine with fewer working WANs than the other gives way, and the one
// standing by takes note of the addresses the one in charge has given out.
// Each answer is signed with the shared password over a fresh number, so it
// cannot be made up or sent again.

import (
	"context"
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"slices"
	"strconv"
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

type peerAnswer struct {
	State []byte // PeerState, signed as it is
	MAC   []byte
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

func (s *Server) signed(password string, parts ...[]byte) ([]byte, error) {
	s.pair.mu.Lock()
	defer s.pair.mu.Unlock()
	if s.pair.sharedFor != password || s.pair.shared == nil {
		k, err := pbkdf2.Key(sha256.New, password, []byte("aisense-ha-peer"), 600_000, 32)
		if err != nil {
			return nil, err
		}
		s.pair.shared, s.pair.sharedFor = k, password
	}
	h := hmac.New(sha256.New, s.pair.shared)
	for _, p := range parts {
		h.Write(p)
	}
	return h.Sum(nil), nil
}

// haAnswer tells the other machine of the pair how this one is.
func (s *Server) haAnswer(r *http.Request) (any, error) {
	c, err := s.Eng.Confirmed()
	if err != nil {
		return nil, err
	}
	if !c.HA.Enabled || clientIP(r) != c.HA.Peer {
		return nil, httpError{403, "only the other machine of this pair may ask this"}
	}
	nonce, err := hex.DecodeString(r.URL.Query().Get("nonce"))
	if err != nil || len(nonce) != 24 {
		return nil, errors.New("invalid request")
	}
	live, _ := liveWANs(c)
	st := PeerState{WANs: live, Master: compile.InCharge(), Maintenance: s.Eng.Maintenance()}
	if st.Master && r.URL.Query().Get("leases") != "" {
		if b, err := os.ReadFile(s.LeaseFile); err == nil && len(b) <= maxLeases {
			st.Leases = string(b)
		}
	}
	b, err := json.Marshal(st)
	if err != nil {
		return nil, err
	}
	mac, err := s.signed(c.HA.Password, nonce, b)
	return peerAnswer{b, mac}, err
}

func (s *Server) askPeer(ctx context.Context, client *http.Client, c *config.Config) (st PeerState, err error) {
	nonce := make([]byte, 24)
	rand.Read(nonce)
	url := "https://" + net.JoinHostPort(c.HA.Peer, strconv.Itoa(c.Web.Port)) + "/api/ha/peer?nonce=" + hex.EncodeToString(nonce)
	if !compile.InCharge() {
		url += "&leases=1"
	}
	var a peerAnswer
	if err := call(ctx, client, "GET", url, nil, &a); err != nil {
		return st, err
	}
	want, err := s.signed(c.HA.Password, nonce, a.State)
	if err != nil {
		return st, err
	}
	if !hmac.Equal(want, a.MAC) {
		return st, errors.New("the shared password is not the same on both machines")
	}
	return st, json.Unmarshal(a.State, &st)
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
	client := peerClient()
	client.Timeout = 5 * time.Second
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
		st, err := s.askPeer(ctx, client, c)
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
