package web

// The primary of a pair copies its settings to the secondary over the link
// between them. It asks the secondary for a challenge and a digest of what it
// runs; when either side changed since the last copy, it sends the chosen parts,
// encrypted with the shared password, with the challenge inside. The password
// itself never crosses the link, and an old copy cannot be sent again.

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
	"net"
	"net/http"
	"slices"
	"strconv"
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
	nonce      []byte // of the challenge the secondary last gave
	// key makes the digests the secondary gives out say nothing about the
	// settings; they only show a change.
	key []byte
	// What the other machine last said, and when.
	peer PeerState
	seen time.Time
	// shared is derived from the password, which signs the answers.
	sharedFor string
	shared    []byte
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
	if !c.HA.Enabled || c.HA.Role != "secondary" || clientIP(r) != c.HA.Peer {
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
	Nonce, Digest []byte
	Lacking       []string `json:",omitempty"`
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
	n := make([]byte, 24)
	rand.Read(n)
	s.pair.mu.Lock()
	s.pair.nonce = n
	s.pair.mu.Unlock()
	// The primary asks every few seconds, so a missing program is seen soon.
	s.installFollowed(r, c)
	return challenge{n, d, lacking(c)}, nil
}

func (s *Server) haReceive(w http.ResponseWriter, r *http.Request) (any, error) {
	c, err := s.fromPeer(r)
	if err != nil {
		return nil, err
	}
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxSync))
	if err != nil {
		return nil, err
	}
	s.auth.hashing.Lock()
	in, err := backup.Open(b, c.HA.Password)
	s.auth.hashing.Unlock()
	if err != nil || in.Sync == nil {
		return nil, errors.New("the shared password is not the same on both machines")
	}
	s.pair.mu.Lock()
	fresh := s.pair.nonce != nil && hmac.Equal(s.pair.nonce, in.Sync.Nonce)
	if fresh {
		s.pair.nonce = nil
	}
	s.pair.mu.Unlock()
	if !fresh {
		return nil, errors.New("this copy is out of date")
	}
	if in.Sync.Version != s.Plugins.Version {
		return nil, fmt.Errorf("the other machine runs AiSense %s, the primary %s: update both", s.Plugins.Version, in.Sync.Version)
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
	d, err := s.digest(now)
	return challenge{Digest: d}, err
}

// peerClient talks to the other machine of the pair.
func peerClient() *http.Client {
	return &http.Client{Timeout: 2 * time.Minute, Transport: &http.Transport{
		// The certificate is the machine's own. What is sent is encrypted and
		// signed with the shared password, so a stranger learns nothing.
		TLSClientConfig:     &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS12},
		TLSHandshakeTimeout: 10 * time.Second,
		DialContext:         (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
		DisableKeepAlives:   true,
	}}
}

// HASync keeps the two machines of a pair together.
func (s *Server) HASync(ctx context.Context) {
	go s.watchPeer(ctx)
	s.copySettings(ctx)
}

// copySettings runs on the primary and keeps the secondary's settings like its own.
func (s *Server) copySettings(ctx context.Context) {
	client := peerClient()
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
			if err == nil && (!c.HA.Enabled || c.HA.Role == "primary") {
				s.pair.note(nil)
			}
			continue
		}
		sent, theirs, err = s.copyToPeer(ctx, client, c, sent, theirs)
		if ctx.Err() == nil {
			s.pair.note(err)
		}
	}
}

func (s *Server) copyToPeer(ctx context.Context, client *http.Client, c *config.Config, sent, theirs []byte) ([]byte, []byte, error) {
	url := "https://" + net.JoinHostPort(c.HA.Peer, strconv.Itoa(c.Web.Port)) + "/api/ha/"
	mine, accounts, err := s.shared(c, c.HA.Copy)
	if err != nil {
		return nil, nil, err
	}
	// The parts are in the sum too, so choosing others sends again.
	sum := sha256.Sum256(append(mine, fmt.Sprint(c.HA.Copy, c.HA.Password)...))
	var ask challenge
	if err := call(ctx, client, "GET", url+"challenge", nil, &ask); err != nil {
		return sent, theirs, err
	}
	s.pair.mu.Lock()
	// Only names known here are shown.
	s.pair.lacking = slices.DeleteFunc(ask.Lacking, func(n string) bool { _, ok := optional[n]; return !ok })
	s.pair.mu.Unlock()
	if bytes.Equal(sum[:], sent) && bytes.Equal(ask.Digest, theirs) {
		return sent, theirs, nil
	}
	b, err := backup.Seal(&backup.Content{Config: c, Users: accounts,
		Sync: &backup.Sync{Nonce: ask.Nonce, Version: s.Plugins.Version, Parts: c.HA.Copy}}, c.HA.Password, s.Plugins.Version)
	if err != nil {
		return nil, nil, err
	}
	var after challenge
	if err := call(ctx, client, "POST", url+"sync", b, &after); err != nil {
		return nil, nil, err
	}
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
