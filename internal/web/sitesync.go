package web

// Sync between places. The source answers on a port of its own to machines
// whose code it was given; a receiver fetches from it, checks it is the source
// it was given, and brings the chosen parts up to date. Nothing flows from a
// receiver to the source.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"aisense/internal/config"
	"aisense/internal/engine"
	"aisense/internal/trace"
	"aisense/internal/users"
)

type siteContent struct {
	Version string         `json:"version"`
	Config  *config.Config `json:"config"`
	Users   []users.User   `json:"users,omitempty"`
	// Networks are the inside networks, for the receiver to choose its own.
	Networks []config.SiteNet `json:"networks"`
}

// siteState is what a receiver remembers, kept over restarts.
type siteState struct {
	Source string // address and code it came from
	// Base are the Items of what of the source was last in effect here, or was
	// declined.
	Base      map[string][]byte
	Pending   []config.Question // what waits for the administrator
	Questions []config.Question // and what needs a decision
	Skipped   []string
	Networks  []config.SiteNet // of the source
	Seen      string           // sum of what the source sent
	At        time.Time        // of the last successful fetch
	Error     string
}

type sitePair struct {
	mu   sync.Mutex // one fetch at a time, and the state file
	seen map[string]time.Time
}

func (s *Server) siteFile() string {
	return filepath.Join(filepath.Dir(s.SeenFile), "site-sync")
}

func (s *Server) siteLoad() (st siteState) {
	b, err := os.ReadFile(s.siteFile())
	if err == nil {
		if err := json.Unmarshal(b, &st); err != nil {
			trace.Warnf("sync between places: what was received last: %v", err)
			st = siteState{}
		}
	}
	return st
}

func (s *Server) siteSave(st siteState) error {
	b, err := json.Marshal(st)
	if err != nil {
		return err
	}
	return engine.WriteFile(s.siteFile(), b, 0o600)
}

// receiver names the machine asking, if its code was given to this source.
func receiver(cs *tls.ConnectionState, c *config.Config) (string, bool) {
	if cs == nil || len(cs.PeerCertificates) == 0 || c.Site.Role != "source" {
		return "", false
	}
	code := codeOf(cs.PeerCertificates[0])
	for _, r := range c.Site.Receivers {
		if r.Key == code {
			return r.Name, true
		}
	}
	return "", false
}

func (s *Server) siteHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/site/settings", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.siteSettings(r)
		reply(w, out, err)
	})
	return mux
}

func (s *Server) siteSettings(r *http.Request) (any, error) {
	c, err := s.Eng.Confirmed()
	if err != nil {
		return nil, err
	}
	name, ok := receiver(r.TLS, c)
	if !ok {
		return nil, httpError{403, "this machine is not among the receivers of the source"}
	}
	var parts []string
	for _, p := range strings.Split(r.URL.Query().Get("parts"), ",") {
		if slices.Contains(config.SiteParts, p) {
			parts = append(parts, p)
		}
	}
	out := siteContent{Version: s.Plugins.Version, Config: c.SiteContent(parts), Networks: c.SiteNets()}
	if slices.Contains(parts, "users") {
		if out.Users, err = s.Users.Export(); err != nil {
			return nil, err
		}
	}
	s.site.mu.Lock()
	if s.site.seen == nil {
		s.site.seen = map[string]time.Time{}
	}
	s.site.seen[name] = time.Now()
	s.site.mu.Unlock()
	return out, nil
}

// serveSite answers receivers while this machine is a source.
func (s *Server) serveSite(ctx context.Context) {
	var srv *http.Server
	stop := func() {
		if srv != nil {
			srv.Close()
			srv = nil
		}
	}
	defer stop()
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for {
		c, err := s.Eng.Confirmed()
		if err == nil && c.Site.Role == "source" && len(c.Site.Receivers) > 0 {
			if srv == nil {
				conf, err := s.pairTLS()
				var l net.Listener
				if err == nil {
					port := s.SitePort
					if port == 0 {
						port = config.SitePort
					}
					l, err = net.Listen("tcp", ":"+strconv.Itoa(port))
				}
				if err != nil {
					trace.Errorf("sync between places: %v", err)
				} else {
					srv = &http.Server{Handler: s.siteHandler(), TLSConfig: conf, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: time.Minute, ErrorLog: log.New(discardTLS{}, "", 0)}
					go srv.ServeTLS(l, "", "")
				}
			}
		} else {
			stop()
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// discardTLS drops the lines of handshakes that strangers break off.
type discardTLS struct{}

func (discardTLS) Write(p []byte) (int, error) { return len(p), nil }

// SiteSync runs both ends; a receiver fetches once a minute.
func (s *Server) SiteSync(ctx context.Context) {
	go s.serveSite(ctx)
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	said := ""
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(10 * time.Second):
		}
		if err := s.siteFetch(ctx, nil); err != nil && err.Error() != said {
			said = err.Error()
			trace.Warnf("sync between places: %v", err)
		} else if err == nil {
			said = ""
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// siteTake is what the administrator decided about what waits.
type siteTake struct {
	Seen    string
	Theirs  map[string]bool // answers to the questions
	Decline []string        // keys of changes not wanted
}

// siteFetch looks at what the source has. The parts that take effect by
// themselves do so; of the others it notes what would change. With take, that
// goes into the draft, to be looked at and applied; accounts count at once.
func (s *Server) siteFetch(ctx context.Context, take *siteTake) (err error) {
	c, err := s.Eng.Confirmed()
	if err != nil || c.Site.Role != "receiver" || c.Site.Source == "" || c.Site.SourceKey == "" || len(c.Site.Parts) == 0 {
		return nil
	}
	s.site.mu.Lock()
	defer s.site.mu.Unlock()
	st := s.siteLoad()
	if from := c.Site.Source + " " + c.Site.SourceKey; st.Source != from {
		st = siteState{Source: from} // another source: nothing is known of it
	}
	defer func() {
		st.Error = ""
		if err != nil {
			st.Error = err.Error()
		}
		if serr := s.siteSave(st); err == nil {
			err = serr
		}
	}()

	got, err := s.siteGet(ctx, c)
	if err != nil {
		return err
	}
	if got.Version != s.Plugins.Version {
		return fmt.Errorf("the source runs AiSense %s, this machine %s: update both", got.Version, s.Plugins.Version)
	}
	st.Networks = got.Networks
	raw, err := json.Marshal([]any{got.Config, got.Users, got.Networks, c.Site.Map})
	if err != nil {
		return err
	}
	seen := fmt.Sprintf("%x", sha256.Sum256(raw))
	parts := c.Site.Parts
	renamed, left := c.Renamed(got.Config, got.Networks)
	fitted, skipped := c.Fit(renamed, parts)
	skipped = append(left, skipped...)
	sent, err := config.SiteItems(fitted)
	if err != nil {
		return err
	}
	withAccounts := slices.Contains(parts, "users")
	var mine []users.User
	if withAccounts {
		if mine, err = s.Users.Export(); err != nil {
			return err
		}
		items, err := config.Items("", map[string]any{"accounts": got.Users})
		if err != nil {
			return err
		}
		maps.Copy(sent, items)
	}
	// What has arrived: in effect here as the source has it, or gone on both.
	// Entries are compared with that the next time.
	base := map[string][]byte{}
	maps.Copy(base, st.Base)
	arrived := func() error {
		have, err := c.SiteState()
		if err != nil {
			return err
		}
		accounts, err := config.Items("", map[string]any{"accounts": mine})
		if err != nil {
			return err
		}
		maps.Copy(have, accounts)
		for k, v := range sent {
			if bytes.Equal(have[k], v) {
				base[k] = v
			}
		}
		for k := range base {
			if _, ok := sent[k]; !ok {
				if _, ok := have[k]; !ok {
					delete(base, k)
				}
			}
		}
		st.Base = base
		return nil
	}
	if err := arrived(); err != nil {
		return err
	}
	st.Skipped, st.Seen, st.At = skipped, seen, time.Now()

	// What takes effect by itself.
	if auto := c.Site.Auto; len(auto) > 0 {
		probe := &config.Merger{Base: base}
		if _, err := c.FollowSite(fitted, auto, probe); err != nil {
			return err
		}
		if len(probe.Changes) > 0 {
			if _, err := s.Eng.Backup(); err != nil {
				return err
			}
			if _, err := s.Eng.FollowWith(func(running, draft *config.Config) (*config.Config, *config.Config, error) {
				next, err := running.FollowSite(fitted, auto, &config.Merger{Base: base})
				if err != nil {
					return nil, nil, err
				}
				edited, err := draft.FollowSite(fitted, auto, &config.Merger{Base: base})
				return next, edited, err
			}); err != nil {
				return err
			}
			log.Printf("sync between places: %d changes of %s taken over by themselves", len(probe.Changes), c.Site.Source)
			if c, err = s.Eng.Confirmed(); err != nil {
				return err
			}
		}
		if slices.Contains(auto, "users") {
			m := &config.Merger{Base: base, Follow: true}
			var both struct {
				Accounts []users.User `json:"accounts"`
			}
			if err := m.Add("", map[string]any{"accounts": mine}, map[string]any{"accounts": got.Users}, &both); err != nil {
				return err
			}
			if len(m.Changes) > 0 {
				if err := s.siteAccounts(both.Accounts); err != nil {
					return err
				}
				if mine, err = s.Users.Export(); err != nil {
					return err
				}
			}
		}
		if err := arrived(); err != nil {
			return err
		}
	}

	merger := func(t *siteTake) *config.Merger {
		m := &config.Merger{Base: base, Follow: true}
		if t != nil {
			m.Theirs, m.Decline = t.Theirs, map[string]bool{}
			for _, k := range t.Decline {
				m.Decline[k] = true
			}
		}
		return m
	}
	// The accounts are compared like the entries of a list.
	followAccounts := func(m *config.Merger) ([]users.User, error) {
		var both struct {
			Accounts []users.User `json:"accounts"`
		}
		if !withAccounts {
			return nil, nil
		}
		err := m.Add("", map[string]any{"accounts": mine}, map[string]any{"accounts": got.Users}, &both)
		return both.Accounts, err
	}
	// What would change, seen from the draft: what is there already waits only
	// for Apply.
	look := func() (pending, questions []config.Question, err error) {
		draft := s.Eng.Draft()
		m := merger(nil)
		if _, err := draft.FollowSite(fitted, parts, m); err != nil {
			return nil, nil, err
		}
		if _, err := followAccounts(m); err != nil {
			return nil, nil, err
		}
		return m.Changes, m.Questions, nil
	}
	if st.Pending, st.Questions, err = look(); err != nil || take == nil {
		return err
	}

	if take.Seen != seen {
		return errors.New("the source changed meanwhile: look at the list again")
	}
	for _, q := range st.Questions {
		if _, ok := take.Theirs[q.Key]; !ok {
			return errors.New("answer every question first")
		}
	}
	// Everything is worked out before anything changes.
	m := merger(take)
	people, err := followAccounts(m)
	if err != nil {
		return err
	}
	if _, err := s.Eng.Backup(); err != nil {
		return err
	}
	if err := s.Eng.EditDraft(func(draft *config.Config) (*config.Config, error) {
		return draft.FollowSite(fitted, parts, merger(take))
	}); err != nil {
		return err
	}
	if withAccounts {
		if err := s.siteAccounts(people); err != nil {
			return err
		}
	}
	// What was not wanted is not offered again until the source changes it.
	declined := func(q config.Question) {
		for _, k := range q.Keys {
			if v, ok := sent[k]; ok {
				base[k] = v
			} else {
				delete(base, k)
			}
		}
	}
	for _, q := range append(slices.Clone(st.Pending), st.Questions...) {
		if slices.Contains(take.Decline, q.Key) {
			declined(q)
		} else if theirs, asked := take.Theirs[q.Key]; asked && !theirs {
			declined(q)
		}
	}
	st.Pending, st.Questions, err = look()
	return err
}

func (s *Server) siteAccounts(people []users.User) error {
	gone, err := s.Users.Replace(people)
	if err != nil {
		return err
	}
	for _, name := range gone {
		s.auth.logoutUser(name)
	}
	s.accountsChanged()
	return nil
}

func (s *Server) siteGet(ctx context.Context, c *config.Config) (*siteContent, error) {
	cert, err := s.identity()
	if err != nil {
		return nil, err
	}
	// A source that cannot be reached must be said soon: "Fetch now" waits behind
	// the round that is already asking it.
	client := &http.Client{Timeout: time.Minute, Transport: &http.Transport{DisableKeepAlives: true,
		TLSHandshakeTimeout: 10 * time.Second, DialContext: (&net.Dialer{Timeout: 10 * time.Second}).DialContext, TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{cert},
			// The code of its key is what says who it is, not a name.
			InsecureSkipVerify: true,
			VerifyConnection: func(cs tls.ConnectionState) error {
				if len(cs.PeerCertificates) == 0 || codeOf(cs.PeerCertificates[0]) != c.Site.SourceKey {
					return errors.New("the source does not have the key that was paired with")
				}
				return nil
			},
		}}}
	port := s.SitePort
	if port == 0 {
		port = config.SitePort
	}
	var got siteContent
	url := "https://" + net.JoinHostPort(c.Site.Source, strconv.Itoa(port)) + "/api/site/settings?parts=" + strings.Join(c.Site.Parts, ",")
	if err := call(ctx, client, "GET", url, nil, &got); err != nil {
		return nil, err
	}
	if got.Config == nil {
		return nil, errors.New("invalid answer from the source")
	}
	return &got, nil
}

func (s *Server) siteRoutes(api func(string, handler)) {
	api("GET /api/site", func(*http.Request) (any, error) {
		s.site.mu.Lock()
		defer s.site.mu.Unlock()
		st := s.siteLoad()
		seen := map[string]time.Time{}
		maps.Copy(seen, s.site.seen)
		// What the draft would pair, so that a choice shows at once.
		pairs := s.Eng.Draft().SitePairs(st.Networks)
		return map[string]any{"code": s.pairCode(), "at": st.At, "error": st.Error, "version": st.Seen, "pending": append([]config.Question{}, st.Pending...),
			"questions": append([]config.Question{}, st.Questions...), "skipped": append([]string{}, st.Skipped...), "seen": seen, "networks": append([]config.SiteNet{}, st.Networks...), "pairs": pairs}, nil
	})
	api("POST /api/site/sync", func(r *http.Request) (any, error) { return true, s.siteFetch(r.Context(), nil) })
	api("POST /api/site/take", func(r *http.Request) (any, error) {
		var in siteTake
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			return nil, err
		}
		log.Printf("sync between places: taken into the draft from %s, %d left out", from(r), len(in.Decline))
		return true, s.siteFetch(r.Context(), &in)
	})
}
