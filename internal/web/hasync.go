package web

// The primary of a pair copies its settings to the secondary over the link
// between them, see hapair.go. It asks the secondary for a digest of what it
// runs, and sends the chosen parts when either side changed since the last
// copy, unless somebody changed them on the secondary, see haconflict.go.

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"aisense/internal/backup"
	"aisense/internal/config"
	"aisense/internal/trace"
	"aisense/internal/users"
)

// maxSync is the largest copy the secondary takes.
const maxSync = 8 << 20

type pairState struct {
	mu      sync.Mutex
	at      time.Time // of the last copy sent or received
	problem string
	lacking []string // what the other machine has switched on and not installed
	// On the secondary: an installation is running, and when one last failed.
	installing bool
	tried      time.Time
	// key makes the digests the secondary gives out say nothing about the
	// settings; they only show a change.
	key []byte
	// What the other machine last said, and when.
	peer  PeerState
	seen  time.Time
	keyMu sync.Mutex
	cert  tls.Certificate // this machine's key for the pair
	// On the primary, when the secondary was changed by hand: the parts that
	// differ, what it runs then, and what the administrator chose.
	differ    []string
	theirs    []byte
	overwrite []byte // write over it while it runs this
	taken     []byte // its settings were put into the draft here
	mineThen  []byte // what this machine ran then
}

// other is what the other machine last said, and whether that was just now.
func (p *pairState) other() (PeerState, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.peer, time.Since(p.seen) < 15*time.Second
}

func (p *pairState) status() (time.Time, string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.at, p.problem
}

func (p *pairState) done() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.at, p.problem = time.Now(), ""
}

// note keeps what went wrong, and logs it when it is new.
func (p *pairState) note(err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	if msg != "" && msg != p.problem {
		trace.Warnf("High availability: the settings were not copied to the other machine: %s", msg)
	}
	p.problem = msg
}

// fromPeer refuses all but the other machine of the pair, when this one is the
// secondary.
func (s *Server) fromPeer(r *http.Request) (*config.Config, error) {
	c, err := s.Eng.Confirmed()
	if err != nil {
		return nil, err
	}
	if !c.HA.Enabled || c.HA.Role != "secondary" || clientIP(r) != c.HA.Peer || !isPeer(r.TLS, c) {
		trace.Detail("copy of settings refused from %s", from(r))
		return nil, httpError{403, "only the primary of this pair may do this, and only to the secondary"}
	}
	return c, nil
}

// shared is what the digests are made of: the named parts and nothing else.
func (s *Server) shared(c *config.Config, parts []string) ([]byte, []users.User, error) {
	var accounts []users.User
	if slices.Contains(parts, "users") {
		var err error
		if accounts, err = s.Users.Export(); err != nil {
			return nil, nil, err
		}
	}
	base := &config.Config{}
	for _, i := range c.Interfaces { // DHCP is copied into interfaces that exist
		base.Interfaces = append(base.Interfaces, config.Interface{ID: i.ID})
	}
	b, err := json.Marshal([]any{base.TakeFrom(c, parts), accounts})
	return b, accounts, err
}

func (s *Server) digest(c *config.Config) ([]byte, error) {
	var all []string
	for _, p := range config.SyncParts {
		all = append(all, p.ID)
	}
	b, _, err := s.shared(c, all)
	if err != nil {
		return nil, err
	}
	s.pair.mu.Lock()
	defer s.pair.mu.Unlock()
	if s.pair.key == nil {
		s.pair.key = make([]byte, 32)
		rand.Read(s.pair.key)
	}
	h := hmac.New(sha256.New, s.pair.key)
	h.Write(b)
	return h.Sum(nil), nil
}

type challenge struct {
	Digest  []byte
	Lacking []string `json:",omitempty"`
	// Changed lists the copied parts changed on the secondary by hand, and Now
	// is what it runs of the parts asked about.
	Changed []string `json:",omitempty"`
	Now     []byte   `json:",omitempty"`
}

func (s *Server) haChallenge(r *http.Request) (any, error) {
	c, err := s.fromPeer(r)
	if err != nil {
		return nil, err
	}
	d, err := s.digest(c)
	if err != nil {
		return nil, err
	}
	changed, _ := s.edited(c)
	now, err := s.partSum(c, strings.Split(r.URL.Query().Get("parts"), ",")...)
	if err != nil {
		return nil, err
	}
	// The primary asks every few seconds, so a missing program is seen soon.
	s.installFollowed(r, c)
	return challenge{Digest: d, Lacking: lacking(c), Changed: changed, Now: now}, nil
}

func (s *Server) haReceive(w http.ResponseWriter, r *http.Request) (any, error) {
	c, err := s.fromPeer(r)
	if err != nil {
		return nil, err
	}
	var in backup.Content
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxSync)).Decode(&in); err != nil || in.Sync == nil || in.Config == nil {
		return nil, errors.New("invalid request")
	}
	if in.Sync.Version != s.Plugins.Version {
		return nil, fmt.Errorf("the other machine runs AiSense %s, the primary %s: update both", s.Plugins.Version, in.Sync.Version)
	}
	changedHere, had := s.edited(c)
	if len(changedHere) > 0 && !in.Sync.Force {
		return nil, errors.New("the settings were changed on the secondary")
	}
	// A copy of what was here before it is written over, kept under History.
	if len(changedHere) > 0 || !had {
		if _, err := s.Eng.Backup(); err != nil {
			return nil, err
		}
	}
	changed, err := s.Eng.Follow(in.Config, in.Sync.Parts)
	if err != nil {
		return nil, err
	}
	if slices.Contains(in.Sync.Parts, "users") {
		gone, err := s.Users.Replace(in.Users)
		if err != nil {
			return nil, err
		}
		for _, name := range gone {
			s.auth.logoutUser(name) // old rights end now
		}
		s.accountsChanged()
	}
	s.pair.done()
	if changed {
		log.Printf("High availability: settings taken over from the primary")
	}
	now, err := s.Eng.Confirmed()
	if err != nil {
		return nil, err
	}
	if err := s.keepReceived(now, in.Sync.Parts); err != nil {
		return nil, err
	}
	d, err := s.digest(now)
	return challenge{Digest: d}, err
}

// HASync keeps the two machines of a pair together.
func (s *Server) HASync(ctx context.Context) {
	go s.servePair(ctx)
	go s.watchPeer(ctx)
	s.copySettings(ctx)
}

// copySettings runs on the primary and keeps the secondary's settings like its own.
func (s *Server) copySettings(ctx context.Context) {
	var sent, theirs []byte // what was copied last, and what the other then ran
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		c, err := s.Eng.Confirmed()
		if err != nil || !c.HA.Enabled || c.HA.Role != "primary" || len(c.HA.Copy) == 0 {
			sent, theirs = nil, nil
			s.pair.disagree(nil, nil)
			if err == nil && (!c.HA.Enabled || c.HA.Role == "primary") {
				s.pair.note(nil)
			}
			continue
		}
		sent, theirs, err = s.copyToPeer(ctx, c, sent, theirs)
		if ctx.Err() == nil {
			s.pair.note(err)
		}
	}
}

func (p *pairState) disagree(parts []string, theirs []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.differ, p.theirs = parts, theirs
}

var errChangedThere = errors.New("the settings were changed on the secondary: choose which to keep")

func (s *Server) copyToPeer(ctx context.Context, c *config.Config, sent, theirs []byte) ([]byte, []byte, error) {
	client, err := s.peerClient(c, 2*time.Minute)
	if err != nil {
		return sent, theirs, err
	}
	url := s.peerURL(c)
	mine, accounts, err := s.shared(c, c.HA.Copy)
	if err != nil {
		return nil, nil, err
	}
	// The parts are in the sum too, so choosing others sends again.
	sum := sha256.Sum256(append(mine, fmt.Sprint(c.HA.Copy, c.HA.PeerKey)...))
	var ask challenge
	if err := call(ctx, client, "GET", url+"challenge?parts="+strings.Join(c.HA.Copy, ","), nil, &ask); err != nil {
		return sent, theirs, err
	}
	now, err := s.partSum(c, c.HA.Copy...)
	if err != nil {
		return nil, nil, err
	}
	settled, err := s.partSum(c, applied(c.HA.Copy)...)
	if err != nil {
		return nil, nil, err
	}
	s.pair.mu.Lock()
	// Only names known here are shown.
	s.pair.lacking = slices.DeleteFunc(ask.Lacking, func(n string) bool { _, ok := optional[n]; return !ok })
	// Changed there, and not the same as here by now.
	// A part no longer copied is each machine's own business.
	ask.Changed = slices.DeleteFunc(ask.Changed, func(p string) bool { return !slices.Contains(c.HA.Copy, p) })
	differ := len(ask.Changed) > 0 && !bytes.Equal(ask.Now, now)
	force := len(ask.Changed) > 0 && (!differ || bytes.Equal(s.pair.overwrite, ask.Now) ||
		bytes.Equal(s.pair.taken, ask.Now) && !bytes.Equal(s.pair.mineThen, settled))
	s.pair.mu.Unlock()
	if differ && !force {
		s.pair.disagree(ask.Changed, ask.Now)
		return nil, nil, errChangedThere
	}
	s.pair.disagree(nil, nil)
	if !force && bytes.Equal(sum[:], sent) && bytes.Equal(ask.Digest, theirs) {
		return sent, theirs, nil
	}
	b, err := json.Marshal(&backup.Content{Config: c, Users: accounts,
		Sync: &backup.Sync{Version: s.Plugins.Version, Parts: c.HA.Copy, Force: force}})
	if err != nil {
		return nil, nil, err
	}
	var after challenge
	if err := call(ctx, client, "POST", url+"sync", b, &after); err != nil {
		return nil, nil, err
	}
	s.pair.mu.Lock()
	s.pair.overwrite, s.pair.taken, s.pair.mineThen = nil, nil, nil
	s.pair.mu.Unlock()
	s.pair.done()
	log.Printf("High availability: settings copied to the other machine")
	return sum[:], after.Digest, nil
}

// call talks to the other machine.
func call(ctx context.Context, client *http.Client, method, url string, body []byte, v any) error {
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("the other machine does not answer: %w", err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err != nil {
		return err
	}
	if res.StatusCode != http.StatusOK {
		var e struct{ Error string }
		if json.Unmarshal(b, &e) != nil || e.Error == "" {
			e.Error = res.Status
		}
		return fmt.Errorf("the other machine refused: %s", e.Error)
	}
	return json.Unmarshal(b, v)
}
