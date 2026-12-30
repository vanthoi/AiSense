// Package snapshot keeps automatic copies of the settings files on this
// machine and puts a good copy back when a file is damaged, for example by a
// power cut. Every copy carries a checksum, so a damaged copy is never used.
package snapshot

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// File is a settings file under protection.
type File struct {
	Name, Path string
	Mode       os.FileMode
	Check      func([]byte) error // says whether the content is usable
	Required   bool               // missing counts as damaged once a copy exists
	Volatile   bool               // saved along, but a change alone makes no new copy
	NoCopy     bool               // checked for damage, but not part of the copies
	Aside      bool               // AiSense can start without it, so with no good copy it is moved away
}

type Store struct {
	Dir   string
	Files []File
	Keep  int // copies to keep; 0 keeps all
}

type copyFile struct {
	Format int               `json:"format"`
	Sum    string            `json:"sha256"`
	Files  map[string][]byte `json:"files"`
}

const layout = "20060102-150405.000"

func sum(files map[string][]byte) string {
	h := sha256.New()
	for _, n := range slices.Sorted(maps.Keys(files)) {
		fmt.Fprintf(h, "%d:%s%d:", len(n), n, len(files[n]))
		h.Write(files[n])
	}
	return hex.EncodeToString(h.Sum(nil))
}

// List names the copies, newest first.
func (s *Store) List() []string {
	out := []string{}
	m, _ := filepath.Glob(filepath.Join(s.Dir, "*.json"))
	for _, f := range m {
		n := strings.TrimSuffix(filepath.Base(f), ".json")
		if _, err := time.Parse(layout, n); err == nil {
			out = append(out, n)
		}
	}
	slices.Sort(out)
	slices.Reverse(out)
	return out
}

func Time(name string) time.Time { t, _ := time.Parse(layout, name); return t }

// Get returns the files of a copy after checking that it is intact.
func (s *Store) Get(name string) (map[string][]byte, error) {
	if !slices.Contains(s.List(), name) { // so name cannot be a path
		return nil, errors.New("saved copy not found")
	}
	b, err := os.ReadFile(filepath.Join(s.Dir, name+".json"))
	if err != nil {
		return nil, err
	}
	var c copyFile
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, errors.New("this saved copy is damaged")
	}
	if c.Format == 0 { // up to version 0.5.0 a copy was the bare configuration
		return map[string][]byte{"config.json": b}, nil
	}
	if sum(c.Files) != c.Sum {
		return nil, errors.New("this saved copy is damaged")
	}
	return c.Files, nil
}

func (s *Store) newest() (map[string][]byte, string) {
	for _, n := range s.List() {
		if f, err := s.Get(n); err == nil {
			return f, n
		}
	}
	return nil, ""
}

// Take saves a copy if something changed since the last one. A damaged file is
// never saved.
func (s *Store) Take() (bool, error) {
	last, _ := s.newest()
	now, changed := map[string][]byte{}, last == nil
	for _, f := range s.Files {
		if f.NoCopy {
			continue
		}
		b, err := os.ReadFile(f.Path)
		old, had := last[f.Name]
		switch {
		case os.IsNotExist(err) && (!f.Required || f.Volatile):
			changed = changed || had && !f.Volatile
			continue
		case err != nil:
			return false, err
		}
		if !had || !bytes.Equal(old, b) {
			if err := f.Check(b); err != nil {
				return false, fmt.Errorf("%s was not saved because it is damaged: %w", f.Path, err)
			}
			changed = changed || !f.Volatile
		}
		now[f.Name] = b
	}
	if !changed {
		return false, nil
	}
	return true, s.write(s.next(), now)
}

// next is a name that sorts after all others, even when the clock went back.
func (s *Store) next() string {
	t := time.Now().UTC()
	if l := s.List(); len(l) > 0 && !t.After(Time(l[0]).Add(time.Millisecond)) {
		t = Time(l[0]).Add(time.Millisecond)
	}
	return t.Format(layout)
}

func (s *Store) write(name string, files map[string][]byte) error {
	b, _ := json.Marshal(copyFile{1, sum(files), files})
	if err := WriteFile(filepath.Join(s.Dir, name+".json"), b, 0o600); err != nil {
		return err
	}
	l := s.List()
	for i := s.Keep; s.Keep > 0 && i < len(l); i++ {
		if err := os.Remove(filepath.Join(s.Dir, l[i]+".json")); err != nil {
			return err
		}
	}
	return nil
}

// Rewrite changes one file in every intact copy; f returns nil to leave it.
func (s *Store) Rewrite(file string, f func([]byte) []byte) error {
	for _, n := range s.List() {
		files, err := s.Get(n)
		if err != nil || files[file] == nil {
			continue
		}
		if b := f(files[file]); b != nil {
			files[file] = b
			if err := s.write(n, files); err != nil {
				return err
			}
		}
	}
	return nil
}

// Repaired describes a damaged file and what was done about it.
type Repaired struct {
	File   string    `json:"file"`
	Reason string    `json:"reason"`
	From   time.Time `json:"from"` // zero when there was no good copy
}

// Repair checks every file and replaces a damaged one from the newest copy in
// which it is good. The damaged file is kept next to it as "*.damaged".
func (s *Store) Repair() (done []Repaired, err error) {
	for _, f := range s.Files {
		b, rerr := os.ReadFile(f.Path)
		missing := os.IsNotExist(rerr)
		if missing && !f.Required {
			continue
		}
		if rerr == nil {
			rerr = f.Check(b)
		}
		if rerr == nil {
			continue
		}
		r := Repaired{File: f.Path, Reason: rerr.Error()}
		var good []byte
		for _, n := range s.List() {
			if c, err := s.Get(n); err == nil && c[f.Name] != nil && f.Check(c[f.Name]) == nil {
				good, r.From = c[f.Name], Time(n)
				break
			}
		}
		if good == nil && (missing || !f.Aside) {
			if !missing {
				done = append(done, r)
			}
			continue
		}
		if !missing {
			if e := WriteFile(f.Path+".damaged", b, 0o600); e != nil {
				err = errors.Join(err, e)
			}
		}
		if good != nil {
			err = errors.Join(err, WriteFile(f.Path, good, f.Mode))
		} else {
			err = errors.Join(err, os.Remove(f.Path))
		}
		done = append(done, r)
	}
	return done, err
}

// WriteFile replaces path in one step: after a power cut the file is either the
// old or the new one, never half of it.
func WriteFile(path string, b []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".aisense-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	if err == nil {
		err = f.Chmod(mode)
	}
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	if err := os.Rename(f.Name(), path); err != nil {
		return err
	}
	// The new name itself must reach the disk too.
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}
