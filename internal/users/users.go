// Package users is the list of accounts, shared by every service that asks for
// a user name and password. A service that needs accounts adds itself to
// Services and calls Check; it never reads the file itself.
//
// The first account, chosen at installation, lives in the main config and is
// not in this list: it always works and always has full control.
package users

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"

	"aisense/internal/engine"
	"aisense/internal/password"
	"aisense/internal/secret"
)

// What an account may use.
const (
	WebAdmin = "web-admin"
	WebView  = "web-view"
	Portal   = "portal"
	PPPoE    = "pppoe"
)

type Service struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// Services lists what can be granted, in the order the page shows it.
var Services = []Service{
	{WebAdmin, "Web page, full control"},
	{WebView, "Web page, view only"},
	{Portal, "Captive portal (guest network)"},
	{PPPoE, "PPPoE (dial in)"},
}

type User struct {
	Name     string   `json:"name"`
	FullName string   `json:"full_name"`
	Hash     string   `json:"hash,omitempty"`
	Enabled  bool     `json:"enabled"`
	Access   []string `json:"access"`
	// For PPPoE: CHAP and MS-CHAPv2 need the password itself, kept encrypted.
	PPPoEPass string `json:"pppoe_password,omitempty"`
	PPPoEIP   string `json:"pppoe_ip,omitempty"` // always this address
	Stored    bool   `json:"pppoe_stored,omitempty"`
}

func (u User) Can(service string) bool { return u.Enabled && slices.Contains(u.Access, service) }

var (
	reName  = regexp.MustCompile(`^[a-z][a-z0-9._-]{0,31}$`)
	errGone = errors.New("user not found")
)

func (u *User) validate() error {
	if !reName.MatchString(u.Name) {
		return fmt.Errorf("invalid user name %q: start with a lowercase letter, then lowercase letters, digits, dot, hyphen or underscore, at most 32 characters", u.Name)
	}
	if len(u.FullName) > 100 || strings.ContainsFunc(u.FullName, func(r rune) bool { return r < ' ' || r == 0x7f }) {
		return errors.New("the full name is too long or contains control characters")
	}
	if u.Access == nil {
		u.Access = []string{}
	}
	if u.PPPoEIP != "" {
		if a, err := netip.ParseAddr(u.PPPoEIP); err != nil || !a.Is4() {
			return fmt.Errorf("%q is not an IPv4 address", u.PPPoEIP)
		}
	}
	for _, a := range u.Access {
		if !slices.ContainsFunc(Services, func(s Service) bool { return s.ID == a }) {
			return fmt.Errorf("unknown permission %q", a)
		}
	}
	return nil
}

type Store struct {
	path     string
	reserved func() string // the built-in account's name
	mu       sync.Mutex
	list     []User
}

func Open(path string, reserved func() string) (*Store, error) {
	s := &Store{path: path, reserved: reserved}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return s, nil
	}
	if err == nil {
		err = json.Unmarshal(b, &s.list)
	}
	return s, err
}

func (s *Store) index(name string) int {
	return slices.IndexFunc(s.list, func(u User) bool { return u.Name == name })
}

// change edits a copy, so a failed write leaves the list as it was.
func (s *Store) change(f func(l []User) ([]User, error)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	l, err := f(slices.Clone(s.list))
	if err != nil {
		return err
	}
	slices.SortFunc(l, func(a, b User) int { return strings.Compare(a.Name, b.Name) })
	b, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	if err := engine.WriteFile(s.path, b, 0o600); err != nil {
		return err
	}
	s.list = l
	return nil
}

// List returns every account; hashes only for a backup.
func (s *Store) List(hashes bool) []User {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := append([]User{}, s.list...)
	for i := range out {
		out[i].Stored = out[i].PPPoEPass != ""
		if !hashes {
			out[i].Hash, out[i].PPPoEPass = "", ""
		}
	}
	return out
}

func (s *Store) Get(name string) (User, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if i := s.index(name); i >= 0 {
		return s.list[i], true
	}
	return User{}, false
}

func (s *Store) Add(u User, password string) error {
	if err := u.validate(); err != nil {
		return err
	}
	h, err := Hash(password)
	if err != nil {
		return err
	}
	u.Hash, u.PPPoEPass = h, ""
	u.keepForPPPoE(password, "")
	return s.insert(u)
}

func (s *Store) insert(u User) error {
	return s.change(func(l []User) ([]User, error) {
		if s.index(u.Name) >= 0 || u.Name == s.reserved() {
			return nil, fmt.Errorf("user %q already exists", u.Name)
		}
		return append(l, u), nil
	})
}

// Update changes an account; an empty password keeps the current one.
func (s *Store) Update(u User, password string) error {
	if err := u.validate(); err != nil {
		return err
	}
	h := ""
	if password != "" {
		var err error
		if h, err = Hash(password); err != nil {
			return err
		}
	}
	return s.change(func(l []User) ([]User, error) {
		i := s.index(u.Name)
		if i < 0 {
			return nil, errGone
		}
		if u.Hash = h; h == "" {
			u.Hash = l[i].Hash
		}
		u.PPPoEPass = ""
		u.keepForPPPoE(password, l[i].PPPoEPass)
		l[i] = u
		return l, nil
	})
}

// PPPoEPurpose is what the passwords kept for PPPoE are sealed for.
const PPPoEPurpose = "pppoe-user"

// keepForPPPoE keeps a new password, or the earlier one, for who may dial in.
func (u *User) keepForPPPoE(password, earlier string) {
	u.Stored = false
	if !slices.Contains(u.Access, PPPoE) {
		u.PPPoEIP = ""
		return
	}
	if password != "" {
		earlier = secret.Seal(PPPoEPurpose, password)
	}
	u.PPPoEPass = earlier
}

// Export is every account with what a backup needs, readable.
func (s *Store) Export() ([]User, error) {
	l := s.List(true)
	for i := range l {
		var err error
		if l[i].PPPoEPass, err = secret.Open(PPPoEPurpose, l[i].PPPoEPass); err != nil {
			return nil, err
		}
		l[i].Stored = false
	}
	return l, nil
}

func (s *Store) Remove(name string) error {
	return s.change(func(l []User) ([]User, error) {
		i := s.index(name)
		if i < 0 {
			return nil, errGone
		}
		return slices.Delete(l, i, i+1), nil
	})
}

// Restore adds accounts from a backup and returns the names it left out
// because they exist already.
func (s *Store) Restore(l []User) (skipped []string, err error) {
	for _, u := range l {
		if err := u.validate(); err != nil {
			return skipped, err
		}
		if _, ok := s.Get(u.Name); ok || u.Name == s.reserved() {
			skipped = append(skipped, u.Name)
			continue
		}
		u.PPPoEPass = secret.Seal(PPPoEPurpose, u.PPPoEPass)
		if err := s.insert(u); err != nil {
			return skipped, err
		}
	}
	return skipped, nil
}

// Check reports whether the password is right and the account may use service.
func (s *Store) Check(name, password, service string) bool {
	u, ok := s.Get(name)
	if !ok {
		u.Hash = dummy // as slow as for a real account, so names cannot be probed
	}
	return Matches(u.Hash, password) && ok && u.Can(service)
}

var dummy = fmt.Sprintf("pbkdf2-sha256$%d$AAAAAAAAAAAAAAAAAAAAAA$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", password.Iterations)

// Hash and Matches are those of package password.
var (
	Hash    = password.Hash
	Matches = password.Matches
)

// Replace makes the accounts those of another machine, as Export gave them.
// One with the name of this machine's own admin is left out. changed names the
// accounts that are gone or different now.
func (s *Store) Replace(l []User) (changed []string, err error) {
	next := []User{}
	for _, u := range l {
		if err := u.validate(); err != nil {
			return nil, err
		}
		if u.Name == s.reserved() {
			continue
		}
		if u.PPPoEPass != "" {
			u.PPPoEPass = secret.Seal(PPPoEPurpose, u.PPPoEPass)
		}
		next = append(next, u)
	}
	err = s.change(func(old []User) ([]User, error) {
		for _, o := range old {
			i := slices.IndexFunc(next, func(u User) bool { return u.Name == o.Name })
			if i < 0 || next[i].Hash != o.Hash || next[i].Enabled != o.Enabled || !slices.Equal(next[i].Access, o.Access) {
				changed = append(changed, o.Name)
			}
		}
		return next, nil
	})
	return changed, err
}
