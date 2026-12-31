package web

// The secondary remembers what it was given. When somebody changes one of the
// copied parts there, say while the primary was down, the primary does not
// write over it: it asks which of the two to keep.

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"aisense/internal/backup"
	"aisense/internal/config"
	"aisense/internal/engine"
	"aisense/internal/trace"
	"aisense/internal/users"
)

type received struct {
	Version string
	Parts   map[string][]byte // what each copied part was right after the copy
	Items   map[string][]byte // each setting and account then, see config.Items
}

func (s *Server) receivedFile() string {
	return filepath.Join(filepath.Dir(s.SeenFile), "ha-received")
}

func (s *Server) partSum(c *config.Config, parts ...string) ([]byte, error) {
	b, _, err := s.shared(c, parts)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(b)
	return sum[:], nil
}

func (s *Server) keepReceived(c *config.Config, parts []string) error {
	r := received{Version: s.Plugins.Version, Parts: map[string][]byte{}}
	for _, p := range parts {
		sum, err := s.partSum(c, p)
		if err != nil {
			return err
		}
		r.Parts[p] = sum
	}
	_, accounts, err := s.shared(c, parts)
	if err != nil {
		return err
	}
	if r.Items, err = config.Items("", c); err != nil {
		return err
	}
	users, err := config.Items("", map[string]any{"accounts": accounts})
	if err != nil {
		return err
	}
	maps.Copy(r.Items, users)
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return engine.WriteFile(s.receivedFile(), b, 0o600)
}

func (s *Server) lastReceived() (r received, err error) {
	b, err := os.ReadFile(s.receivedFile())
	if err == nil {
		err = json.Unmarshal(b, &r)
	}
	return r, err
}

// edited lists the copied parts changed here since they came, and whether
// anything was ever copied here. After an update the parts may be written
// differently without anyone touching them, so that counts as unchanged.
func (s *Server) edited(c *config.Config) (parts []string, had bool) {
	r, err := s.lastReceived()
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			trace.Warnf("high availability: what was copied here last: %v", err)
		}
		return nil, false
	}
	if r.Version != s.Plugins.Version {
		return nil, true
	}
	for _, p := range config.SyncParts {
		if was, ok := r.Parts[p.ID]; ok {
			if now, err := s.partSum(c, p.ID); err == nil && !bytes.Equal(now, was) {
				parts = append(parts, p.ID)
			}
		}
	}
	return parts, true
}

// haSettings gives the primary what this machine, the secondary, runs, when the
// administrator chose to keep that.
func (s *Server) haSettings(r *http.Request) (any, error) {
	c, err := s.fromPeer(r)
	if err != nil {
		return nil, err
	}
	var all []string
	for _, p := range config.SyncParts {
		all = append(all, p.ID)
	}
	_, accounts, err := s.shared(c, all)
	if err != nil {
		return nil, err
	}
	sync := &backup.Sync{Version: s.Plugins.Version}
	if sync.Now, err = s.partSum(c, strings.Split(r.URL.Query().Get("parts"), ",")...); err != nil {
		return nil, err
	}
	if got, err := s.lastReceived(); err == nil && got.Version == s.Plugins.Version {
		sync.Base = got.Items
	}
	return &backup.Content{Config: c, Users: accounts, Sync: sync}, nil
}

// haResolve ends a disagreement, on the primary: keep "mine" writes over the
// secondary, keep "theirs" puts its settings into the draft here, "merge" adds
// to the draft only what was newly made there.
func (s *Server) haResolve(r *http.Request) (any, error) {
	var in struct {
		Keep string
		// Theirs answers the questions of a merge. Confirm says the list of what
		// would happen was looked at, Seen which state of the secondary it was.
		Theirs  map[string]bool
		Confirm bool
		Seen    string
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return nil, err
	}
	c, err := s.Eng.Confirmed()
	if err != nil {
		return nil, err
	}
	if !c.HA.Enabled || c.HA.Role != "primary" {
		return nil, errors.New("only the primary decides this")
	}
	s.pair.mu.Lock()
	theirs := s.pair.theirs
	changed := slices.Clone(s.pair.differ)
	s.pair.mu.Unlock()
	if len(changed) == 0 {
		return nil, errors.New("the two machines do not disagree")
	}
	switch in.Keep {
	case "mine":
		s.pair.mu.Lock()
		s.pair.overwrite = theirs
		s.pair.mu.Unlock()
	case "theirs", "merge":
		if !c.HA.TwoWay {
			return nil, errors.New("one way only: nothing is taken from the secondary")
		}
		client, err := s.peerClient(c, time.Minute)
		if err != nil {
			return nil, err
		}
		var got backup.Content
		if err := call(r.Context(), client, "GET", s.peerURL(c)+"settings?parts="+strings.Join(c.HA.Copy, ","), nil, &got); err != nil {
			return nil, err
		}
		if got.Config == nil || got.Sync == nil || got.Sync.Version != s.Plugins.Version {
			return nil, errors.New("both machines need the same version of AiSense")
		}
		// What is taken is this, not what was seen a few seconds ago.
		theirs = got.Sync.Now
		merge := in.Keep == "merge"
		var m *config.Merger
		if merge {
			if got.Sync.Base == nil {
				return nil, errors.New("merging needs a copy made before: keep one of the two")
			}
			m = &config.Merger{Base: got.Sync.Base, Theirs: in.Theirs}
		}
		if _, err := s.Eng.Backup(); err != nil {
			return nil, err
		}
		// Only what was changed there. The other parts may hold newer work of
		// this machine, which the secondary never got.
		state, err := json.Marshal([]any{got.Config, got.Users})
		if err != nil {
			return nil, err
		}
		seen := fmt.Sprintf("%x", sha256.Sum256(state))
		accounts := got.Users
		takeUsers := slices.Contains(changed, "users")
		if merge {
			// First what the settings and accounts would ask: with a question
			// open nothing is changed.
			if takeUsers {
				mine, err := s.Users.Export()
				if err != nil {
					return nil, err
				}
				var both struct {
					Accounts []users.User `json:"accounts"`
				}
				if err := m.Add("", map[string]any{"accounts": mine}, map[string]any{"accounts": got.Users}, &both); err != nil {
					return nil, err
				}
				accounts = both.Accounts
			}
			probe := &config.Merger{Base: m.Base, Theirs: m.Theirs}
			draft := s.Eng.Draft()
			if err := probe.Add("", draft, draft.TakeFrom(got.Config, changed), &config.Config{}); err != nil {
				return nil, err
			}
			// Nothing is taken unseen, also what fits without a question: a
			// stranger in the secondary would add, not only change.
			if !in.Confirm || in.Seen != seen || m.Open()+probe.Open() > 0 {
				return mergeResult{Preview: true, Seen: seen,
					Ask:   append(append([]config.Question{}, probe.Questions...), m.Questions...),
					Added: append(append([]string{}, probe.Added...), m.Added...)}, nil
			}
		}
		if _, err := s.Eng.Backup(); err != nil {
			return nil, err
		}
		// Only what was changed there. The other parts may hold newer work of
		// this machine, which the secondary never got.
		if merge {
			if err := s.Eng.MergeIntoDraft(got.Config, changed, m); err != nil {
				return nil, err
			}
		} else if err := s.Eng.TakeIntoDraft(got.Config, changed); err != nil {
			return nil, err
		}
		if takeUsers {
			gone, err := s.Users.Replace(accounts)
			if err != nil {
				return nil, err
			}
			for _, name := range gone {
				s.auth.logoutUser(name)
			}
			s.accountsChanged()
		}
		mine, err := s.partSum(c, applied(c.HA.Copy)...)
		if err != nil {
			return nil, err
		}
		// Is something left to Apply? Accounts count at once.
		waits := len(applied(changed)) > 0
		if merge && waits {
			now, err := s.partSum(s.Eng.Draft(), applied(c.HA.Copy)...)
			if err != nil {
				return nil, err
			}
			waits = !bytes.Equal(now, mine)
		}
		s.pair.mu.Lock()
		if waits {
			s.pair.taken, s.pair.mineThen = theirs, mine
		} else {
			s.pair.overwrite = theirs
		}
		s.pair.mu.Unlock()
		if merge {
			log.Printf("High availability: merged from the secondary, set from %s: %d added", from(r), len(m.Added))
			return mergeResult{Added: m.Added, Waits: waits}, nil
		}
	default:
		return nil, errors.New("invalid request")
	}
	log.Printf("High availability: the administrator keeps the settings of %s, set from %s", in.Keep, from(r))
	return true, nil
}

type mergeResult struct {
	Preview bool              `json:"preview"` // nothing was changed yet
	Seen    string            `json:"seen,omitempty"`
	Ask     []config.Question `json:"ask"`
	Added   []string          `json:"added"`
	Waits   bool              `json:"waits"` // something is in the draft, to Apply
}

// applied are the parts that only count once applied: all but the accounts.
func applied(parts []string) []string {
	return slices.DeleteFunc(slices.Clone(parts), func(p string) bool { return p == "users" })
}

// different is the copied parts on which the two disagree.
func (p *pairState) different() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string{}, p.differ...)
}
