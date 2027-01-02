package web

import (
	"aisense/internal/snapshot"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"aisense/internal/ai"
	"aisense/internal/backup"
	"aisense/internal/config"
	"aisense/internal/notify"
	"aisense/internal/offbox"
	"aisense/internal/trace"
)

// Offbox remembers what was sent elsewhere.
type Offbox struct {
	dir     string
	sending sync.Mutex // one transfer at a time: they share files in dir
	mu      sync.Mutex
	offboxState
}

type offboxState struct {
	Hash  string    `json:"hash,omitempty"` // of what was sent last
	At    time.Time `json:"at,omitzero"`
	Name  string    `json:"name,omitempty"`
	Error string    `json:"error,omitempty"`
	Tried time.Time `json:"tried,omitzero"`
	Told  string    `json:"told,omitempty"` // the newer version the owner was told of
}

// NewOffbox keeps its files in dir.
func NewOffbox(dir string) *Offbox {
	o := &Offbox{dir: dir}
	if b, err := os.ReadFile(filepath.Join(dir, "state.json")); err == nil {
		if err := json.Unmarshal(b, &o.offboxState); err != nil {
			trace.Errorf("%s is damaged: %v", filepath.Join(dir, "state.json"), err)
		}
	}
	return o
}

func (o *Offbox) state() offboxState {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.offboxState
}

func (o *Offbox) set(f func(*offboxState)) {
	o.mu.Lock()
	defer o.mu.Unlock()
	f(&o.offboxState)
	b, err := json.Marshal(o.offboxState)
	if err == nil {
		if err = os.MkdirAll(o.dir, 0o700); err == nil {
			err = snapshot.WriteFile(filepath.Join(o.dir, "state.json"), b, 0o600)
		}
	}
	if err != nil {
		trace.Errorf("backup elsewhere: %v", err)
	}
}

// content is everything a backup holds.
func (s *Server) content() (*backup.Content, error) {
	c, err := s.Eng.Confirmed()
	if err != nil {
		return nil, err
	}
	plugins, err := s.Plugins.Backup()
	if err != nil {
		return nil, err
	}
	accounts, err := s.Users.Export()
	if err != nil {
		return nil, err
	}
	provider, keys, models := s.AI.Keys()
	content := &backup.Content{Config: c, ClaudeKey: keys[ai.Claude], AIProvider: provider, AIKeys: keys, AIModels: models, Plugins: plugins, Users: accounts}
	_, content.Vouchers = s.Eng.Portal()
	if s.Activity != nil {
		content.Monitoring = s.Activity.Export()
	}
	if s.Guests != nil {
		content.Guests = s.Guests.Export()
	}
	if s.Announced != nil {
		content.Announced = s.Announced.Names()
	}
	return content, nil
}

var reUnsafe = regexp.MustCompile(`[^A-Za-z0-9-]`)

// The files of this machine at the destination; others are never touched.
func offboxNames(c *config.Config) (prefix string, mine *regexp.Regexp) {
	prefix = "aisense-" + reUnsafe.ReplaceAllString(c.Hostname, "-") + "-"
	return prefix, regexp.MustCompile(`^` + regexp.QuoteMeta(prefix) + `\d{8}-\d{6}\.aisense-backup$`)
}

// sendOffbox sends a backup if it is due, or in any case when asked by hand.
func (s *Server) sendOffbox(ctx context.Context, byHand bool) (err error) {
	s.Offbox.sending.Lock()
	defer s.Offbox.sending.Unlock()
	live, _ := s.Eng.Live()
	o := live.Offbox
	if !o.Enabled {
		return errors.New("backup elsewhere is off: turn it on, save and apply")
	}
	content, err := s.content()
	if err != nil {
		return err
	}
	b, err := json.Marshal(content)
	if err != nil {
		return err
	}
	to, _ := json.Marshal([]string{o.Kind, o.Address, o.User, o.Path, o.Encrypt, o.Cloud})
	h := sha256.Sum256(append(b, to...))
	hash, was := hex.EncodeToString(h[:]), s.Offbox.state()
	due := hash != was.Hash
	if o.Daily {
		due = time.Since(was.At) >= 24*time.Hour || was.Hash == ""
	}
	if !byHand && !due {
		return nil
	}
	defer func() {
		s.Offbox.set(func(st *offboxState) {
			st.Tried, st.Error = time.Now(), ""
			if err != nil {
				st.Error = err.Error()
			}
		})
	}()
	sealed, err := backup.Seal(content, o.Encrypt, s.Plugins.Version)
	if err != nil {
		return err
	}
	ctx, end := context.WithTimeout(ctx, 3*time.Minute)
	defer end()
	prefix, mine := offboxNames(live)
	name := prefix + time.Now().Format("20060102-150405") + ".aisense-backup"
	if o.Kind == "email" {
		text := "The settings of " + live.Hostname + ", encrypted with your backup password. To restore: Diagnostics, Backup & restore."
		if err := notify.MailFile(ctx, live.Notify.Email, o.Address, "AiSense "+live.Hostname+": backup", text, name, sealed); err != nil {
			return err
		}
		s.Offbox.set(func(st *offboxState) { st.Hash, st.At, st.Name = hash, time.Now(), name })
		return nil // a mailbox keeps what it gets
	}
	store, err := offbox.Open(o, s.Offbox.dir)
	if err != nil {
		return err
	}
	if err := store.Put(ctx, name, sealed); err != nil {
		return err
	}
	s.Offbox.set(func(st *offboxState) { st.Hash, st.At, st.Name = hash, time.Now(), name })
	trace.Detail("backup %s sent to %s", name, o.Address)
	// The new file is safe there; only now may old ones go.
	l, err := store.List(ctx)
	if err != nil {
		return err
	}
	l = slices.DeleteFunc(l, func(n string) bool { return !mine.MatchString(n) })
	slices.Sort(l)
	for len(l) > o.Kept() {
		if err := store.Delete(ctx, l[0]); err != nil {
			return err
		}
		l = l[1:]
	}
	return nil
}

// WatchOffbox sends backups when they are due.
func (s *Server) WatchOffbox(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Minute):
		}
		if live, _ := s.Eng.Live(); live.Offbox.Enabled {
			if err := s.sendOffbox(ctx, false); err != nil {
				trace.Warnf("the backup could not be sent elsewhere: %v", err)
			}
		}
	}
}

func (s *Server) offboxStatus(*http.Request) (any, error) {
	key, err := offbox.PublicKey(s.Offbox.dir)
	if err != nil {
		trace.Detail("backup elsewhere: %v", err)
	}
	st := s.Offbox.state()
	return map[string]any{"at": st.At, "name": st.Name, "error": st.Error, "tried": st.Tried, "key": key}, nil
}

func (s *Server) offboxSend(r *http.Request) (any, error) {
	if err := s.sendOffbox(r.Context(), true); err != nil {
		return nil, err
	}
	log.Printf("backup sent elsewhere by %s", from(r))
	return true, nil
}

func (s *Server) offboxStore() (offbox.Store, *regexp.Regexp, error) {
	live, _ := s.Eng.Live()
	if !live.Offbox.Enabled {
		return nil, nil, errors.New("backup elsewhere is off: turn it on, save and apply")
	}
	if live.Offbox.Kind == "email" {
		return nil, nil, errors.New("copies sent by e-mail are in your mailbox: save the attachment and load it under Backup & restore")
	}
	store, err := offbox.Open(live.Offbox, s.Offbox.dir)
	// A new machine reads the files of the old one, whatever its name was.
	return store, regexp.MustCompile(`^aisense-[A-Za-z0-9-]*-\d{8}-\d{6}\.aisense-backup$`), err
}

func (s *Server) offboxFiles(r *http.Request) (any, error) {
	s.Offbox.sending.Lock()
	defer s.Offbox.sending.Unlock()
	store, any, err := s.offboxStore()
	if err != nil {
		return nil, err
	}
	l, err := store.List(r.Context())
	if err != nil {
		return nil, err
	}
	l = slices.DeleteFunc(l, func(n string) bool { return !any.MatchString(n) })
	// By the time in the name, newest first.
	stamp := func(n string) string { return n[len(n)-len("20060102-150405.aisense-backup"):] }
	slices.SortFunc(l, func(a, b string) int { return strings.Compare(stamp(b), stamp(a)) })
	return append([]string{}, l...), nil
}

func (s *Server) offboxRestore(r *http.Request) (any, error) {
	var in struct{ Name, Password string }
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return nil, err
	}
	s.Offbox.sending.Lock()
	store, any, err := s.offboxStore()
	var b []byte
	if err == nil && !any.MatchString(in.Name) {
		err = errors.New("this is not a backup file")
	}
	if err == nil {
		b, err = store.Get(r.Context(), in.Name)
	}
	s.Offbox.sending.Unlock()
	if err != nil {
		return nil, err
	}
	return s.load(r, b, in.Password)
}
