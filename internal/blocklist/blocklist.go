// Package blocklist downloads lists of bad addresses, keeps the last good copy
// of each, and hands them to the engine.
package blocklist

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"aisense/internal/config"
	"aisense/internal/snapshot"
	"aisense/internal/trace"
)

const retry = 15 * time.Minute // after a failed download

// together is how early a list is downloaded to go with one that is due: every
// change in the addresses may start the DNS server again.
const together = 10 * time.Minute

// State is what is known about one list.
type State struct {
	URL     string    `json:"url"`
	Kind    string    `json:"kind"`
	Count   int       `json:"count"`
	Updated time.Time `json:"updated,omitzero"` // when the copy in use was downloaded
	Checked time.Time `json:"checked,omitzero"` // last attempt
	Error   string    `json:"error,omitempty"`
}

type list struct {
	State
	entries []string
}

// Store holds the copies on disk and in memory.
type Store struct {
	Dir string
	// Changed is called after lists got other entries: once for all that were
	// downloaded in one go.
	Changed func()
	// Get downloads; tests replace it.
	Get func(ctx context.Context, url string) ([]byte, error)

	mu      sync.Mutex
	lists   map[string]*list
	version int
	busy    sync.Mutex // one download at a time
	names   *Names
	hits    []Hit
}

func New(dir string) *Store { return &Store{Dir: dir, Get: fetch, lists: map[string]*list{}} }

func fetch(ctx context.Context, url string) ([]byte, error) {
	ctx, end := context.WithTimeout(ctx, time.Minute)
	defer end()
	r, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	a, err := http.DefaultClient.Do(r)
	if err != nil {
		return nil, err
	}
	defer a.Body.Close()
	if a.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the server answered %s", a.Status)
	}
	b, err := io.ReadAll(io.LimitReader(a.Body, maxBytes+1))
	if err == nil && len(b) > maxBytes {
		err = errors.New("the list is too large")
	}
	return b, err
}

func (s *Store) file(id, ext string) string { return filepath.Join(s.Dir, id+ext) }

// load returns the copy of a list, reading it from disk the first time. A copy
// of another address or kind does not count. s.mu is held.
func (s *Store) load(l config.BlockList) *list {
	x := s.lists[l.ID]
	if x == nil {
		x = &list{}
		if b, err := os.ReadFile(s.file(l.ID, ".json")); err == nil && json.Unmarshal(b, &x.State) == nil {
			b, err := os.ReadFile(s.file(l.ID, ".list"))
			if err == nil {
				x.entries, err = Parse(b, x.Kind)
			}
			if err != nil {
				trace.Errorf("the saved copy of block list %s cannot be used: %v", l.ID, err)
				x.State = State{}
			}
			x.Count = len(x.entries)
		}
		s.lists[l.ID] = x
	}
	if x.URL != l.URL || x.Kind != l.Kind {
		*x = list{State: State{URL: l.URL, Kind: l.Kind}}
	}
	return x
}

// Entries returns what a list holds, nothing before the first download. The
// slice is sorted and must not be changed.
func (s *Store) Entries(l config.BlockList) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load(l).entries
}

// Version changes whenever the addresses of any list do.
func (s *Store) Version() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.version
}

func (s *Store) State(l config.BlockList) State {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load(l).State
}

// Update downloads one list. A list that suddenly lost more than half of its
// addresses is taken for damaged, unless the admin asked for this download
// (byHand). On any failure the old copy stays.
func (s *Store) Update(ctx context.Context, l config.BlockList, byHand bool) error {
	changed, err := s.update(ctx, l, byHand)
	if changed {
		s.tell()
	}
	return err
}

func (s *Store) tell() {
	if s.Changed != nil {
		s.Changed()
	}
}

// update is Update without telling; it reports whether the entries are others.
func (s *Store) update(ctx context.Context, l config.BlockList, byHand bool) (bool, error) {
	s.busy.Lock()
	defer s.busy.Unlock()
	s.mu.Lock()
	old := s.load(l).State
	s.mu.Unlock()
	start := time.Now()
	b, err := s.Get(ctx, l.URL)
	var p []string
	if err == nil {
		p, err = Parse(b, l.Kind)
	}
	if err == nil && !byHand && old.Count >= 20 && len(p) < old.Count/2 {
		err = fmt.Errorf("the list shrank from %d to %d entries, the old copy is kept", old.Count, len(p))
	}
	trace.Detail("block list %s: %d bytes, %d usable, %.1f s, %v", l.ID, len(b), len(p), time.Since(start).Seconds(), err)

	s.mu.Lock()
	x := s.load(l)
	x.Checked = time.Now()
	changed := false
	if err == nil {
		changed = !slices.Equal(p, x.entries)
		x.entries, x.Count, x.Updated, x.Error = p, len(p), x.Checked, ""
		if changed {
			s.version++
			err = s.save(l.ID, ".list", []byte(strings.Join(p, "\n")+"\n"))
		}
	}
	if err != nil {
		if x.Error != err.Error() {
			trace.Warnf("block list %q: %v", l.Name, err)
		}
		x.Error = err.Error()
	}
	state, _ := json.Marshal(x.State)
	serr := s.save(l.ID, ".json", state)
	s.mu.Unlock()
	if serr != nil {
		trace.Errorf("block list %s: %v", l.ID, serr)
	}
	if changed {
		log.Printf("block list %q: %d entries", l.Name, len(p))
	}
	return changed, err
}

// Prune removes the saved copies of lists that are no longer configured.
func (s *Store) Prune(keep []config.BlockList) {
	s.busy.Lock()
	defer s.busy.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	files, _ := os.ReadDir(s.Dir)
	for _, f := range files {
		ext := filepath.Ext(f.Name())
		id := strings.TrimSuffix(f.Name(), ext)
		if (ext != ".json" && ext != ".list") || slices.ContainsFunc(keep, func(l config.BlockList) bool { return l.ID == id }) {
			continue
		}
		delete(s.lists, id)
		if err := os.Remove(s.file(id, ext)); err != nil {
			trace.Warnf("block list %s: %v", id, err)
		}
	}
}

func (s *Store) save(id, ext string, b []byte) error {
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return err
	}
	return snapshot.WriteFile(s.file(id, ext), b, 0o600)
}

// Due reports whether a list is to be downloaded now.
func (s *Store) Due(l config.BlockList, every time.Duration, now time.Time) bool {
	x := s.State(l)
	if x.Error != "" || x.Updated.IsZero() {
		return now.Sub(x.Checked) >= retry
	}
	return now.Sub(x.Updated) >= every
}

// Loop downloads the lists in use when their time comes. live returns the
// configuration in effect.
func (s *Store) Loop(ctx context.Context, live func() *config.Config) {
	t := time.NewTicker(10 * time.Second)
	defer t.Stop()
	for {
		s.round(ctx, live().Blocklists, time.Now())
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// round downloads what is due at now, and with it what is due soon after.
func (s *Store) round(ctx context.Context, b config.Blocklists, now time.Time) {
	lists := b.Active()
	if !slices.ContainsFunc(lists, func(l config.BlockList) bool { return s.Due(l, b.Every(), now) }) {
		return
	}
	changed := false
	for _, l := range lists {
		x := s.State(l)
		soon := x.Error == "" && !x.Updated.IsZero() && s.Due(l, b.Every(), now.Add(together))
		if ctx.Err() == nil && (soon || s.Due(l, b.Every(), now)) {
			c, _ := s.update(ctx, l, false) // an error is recorded in its state
			changed = changed || c
		}
	}
	if changed {
		s.tell()
	}
}
