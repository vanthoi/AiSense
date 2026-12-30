// Package geoip tells the country of an address, from the free GeoLite2
// database of MaxMind. It needs an account there: AiSense does not carry the
// database, its license does not allow that.
package geoip

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/netip"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"aisense/internal/snapshot"
	"aisense/internal/trace"
)

const (
	source   = "https://download.maxmind.com/geoip/databases/GeoLite2-Country-CSV/download?suffix=zip"
	maxBytes = 64 << 20
	every    = 7 * 24 * time.Hour
	retry    = 6 * time.Hour // MaxMind limits how often a key may download
)

type span struct {
	from netip.Addr
	bits uint8
	cc   [2]byte
}

// State is what is known about the database.
type State struct {
	Count   int       `json:"count"` // networks
	Updated time.Time `json:"updated,omitzero"`
	Error   string    `json:"error,omitempty"`
}

// Store holds the database on disk and in memory.
type Store struct {
	Dir string
	// Get downloads; tests replace it.
	Get func(ctx context.Context, account, key string) ([]byte, error)

	mu      sync.RWMutex
	spans   []span // sorted by from; the networks do not overlap
	state   State
	key     string // of the last attempt
	checked time.Time
}

func New(dir string) *Store {
	s := &Store{Dir: dir, Get: fetch}
	if i, err := os.Stat(s.file()); err == nil {
		b, err := os.ReadFile(s.file())
		if err == nil {
			s.spans, err = parse(b)
		}
		if err != nil {
			trace.Errorf("the saved GeoIP database cannot be used: %v", err)
		} else {
			s.state = State{Count: len(s.spans), Updated: i.ModTime()}
		}
	}
	return s
}

func (s *Store) file() string { return filepath.Join(s.Dir, "country.zip") }

func fetch(ctx context.Context, account, key string) ([]byte, error) {
	ctx, end := context.WithTimeout(ctx, 5*time.Minute)
	defer end()
	r, err := http.NewRequestWithContext(ctx, "GET", source, nil)
	if err != nil {
		return nil, err
	}
	r.SetBasicAuth(account, key) // not sent on to the host it redirects to
	a, err := http.DefaultClient.Do(r)
	if err != nil {
		return nil, err
	}
	defer a.Body.Close()
	switch a.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, errors.New("MaxMind does not accept the account ID and license key")
	case http.StatusTooManyRequests:
		return nil, errors.New("MaxMind says this key has downloaded too often today")
	default:
		return nil, fmt.Errorf("the server answered %s", a.Status)
	}
	b, err := io.ReadAll(io.LimitReader(a.Body, maxBytes+1))
	if err == nil && len(b) > maxBytes {
		err = errors.New("the file is too large")
	}
	return b, err
}

// table calls row for every line of the file in the archive whose name ends so,
// with the columns asked for.
func table(z *zip.Reader, ending string, columns []string, row func([]string)) error {
	i := slices.IndexFunc(z.File, func(f *zip.File) bool { return strings.HasSuffix(path.Base(f.Name), ending) })
	if i < 0 {
		return fmt.Errorf("the archive has no file %s", ending)
	}
	f, err := z.File[i].Open()
	if err != nil {
		return err
	}
	defer f.Close()
	c := csv.NewReader(io.LimitReader(f, 512<<20))
	c.ReuseRecord = true
	head, err := c.Read()
	if err != nil {
		return err
	}
	at := make([]int, len(columns))
	for i, n := range columns {
		if at[i] = slices.Index(head, n); at[i] < 0 {
			return fmt.Errorf("%s has no column %s", ending, n)
		}
	}
	out := make([]string, len(columns))
	for {
		l, err := c.Read()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		for i, k := range at {
			out[i] = l[k]
		}
		row(out)
	}
}

func parse(b []byte) ([]span, error) {
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return nil, errors.New("this is not the GeoIP database")
	}
	countries := map[string][2]byte{}
	if err := table(z, "Country-Locations-en.csv", []string{"geoname_id", "country_iso_code"}, func(l []string) {
		if len(l[1]) == 2 {
			countries[strings.Clone(l[0])] = [2]byte{l[1][0], l[1][1]}
		}
	}); err != nil {
		return nil, err
	}
	var out []span
	for _, ending := range []string{"Country-Blocks-IPv4.csv", "Country-Blocks-IPv6.csv"} {
		if err := table(z, ending, []string{"network", "geoname_id", "registered_country_geoname_id"}, func(l []string) {
			cc, ok := countries[l[1]]
			if !ok {
				cc, ok = countries[l[2]]
			}
			if p, err := netip.ParsePrefix(l[0]); ok && err == nil {
				out = append(out, span{p.Masked().Addr(), uint8(p.Bits()), cc})
			}
		}); err != nil {
			return nil, err
		}
	}
	if len(out) == 0 {
		return nil, errors.New("the GeoIP database is empty")
	}
	slices.SortFunc(out, func(a, b span) int { return a.from.Compare(b.from) })
	return slices.Clip(out), nil
}

// Country returns the two letter code of the country of ip, or "".
func (s *Store) Country(ip string) string {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return ""
	}
	a = a.Unmap().WithZone("")
	s.mu.RLock()
	defer s.mu.RUnlock()
	i, found := slices.BinarySearchFunc(s.spans, a, func(x span, a netip.Addr) int { return x.from.Compare(a) })
	if !found {
		i--
	}
	if i < 0 || !netip.PrefixFrom(s.spans[i].from, int(s.spans[i].bits)).Contains(a) {
		return ""
	}
	return string(s.spans[i].cc[:])
}

func (s *Store) State() State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state
}

// Refresh downloads the database when it is due: weekly, sooner after a
// failure, and at once with another key.
func (s *Store) Refresh(ctx context.Context, account, key string, now time.Time) {
	if account == "" || key == "" {
		return
	}
	s.mu.Lock()
	due := s.key != account+" "+key && (s.key != "" || s.state.Updated.IsZero()) ||
		(s.state.Updated.IsZero() || now.Sub(s.state.Updated) >= every) && now.Sub(s.checked) >= retry
	if due {
		s.key, s.checked = account+" "+key, now
	}
	s.mu.Unlock()
	if !due {
		return
	}
	b, err := s.Get(ctx, account, key)
	var spans []span
	if err == nil {
		spans, err = parse(b)
	}
	if err == nil {
		if err = os.MkdirAll(s.Dir, 0o700); err == nil {
			err = snapshot.WriteFile(s.file(), b, 0o600)
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		trace.Warnf("GeoIP database: %v", err)
		s.state.Error = err.Error()
		return
	}
	s.spans, s.state = spans, State{Count: len(spans), Updated: now}
	log.Printf("GeoIP database: %d networks", len(spans))
}
