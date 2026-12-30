// Package rescue keeps the firewall working when an update of Ubuntu breaks a
// program it depends on.
//
// Three lines of defence, each for when the one before does not hold:
//   - a copy of the last nft that worked, with its libraries (nft.go);
//   - the packages that worked, to install them again (packages.go);
//   - WAN stays off when no rules can be loaded at all (closed.go).
package rescue

import (
	"bytes"
	"context"
	"crypto/sha256"
	"debug/elf"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"aisense/internal/snapshot"
	"aisense/internal/trace"
)

// Tool is a program of the system with a copy that is known to work.
type Tool struct {
	Name string
	Dir  string // of the copy; empty: there is none

	mu     sync.Mutex
	broken string // why the copy is in use
	sums   map[string]sum
}

type sum struct{ stat, hash string }

// manifest tells what the copy was made of.
type manifest struct {
	Loader string            `json:"loader"`
	Files  map[string]string `json:"files"` // path in the system: SHA-256
}

// NFT is how all of AiSense runs nft.
var NFT = &Tool{Name: "nft"}

// Setup says where copies are kept.
func Setup(state string) { NFT.Dir = filepath.Join(state, "rescue", "nft") }

// Run runs the program of the system. When that fails and it is no longer the
// one the copy was made of, the copy gets a try: if it succeeds, the program
// of the system is at fault.
func (t *Tool) Run(ctx context.Context, stdin string, args ...string) (stdout, stderr []byte, err error) {
	stdout, stderr, err = t.System(ctx, stdin, args...)
	if err == nil {
		t.set("")
		return
	}
	if !t.Changed() {
		return
	}
	o, e, cerr := t.copy(ctx, t.Dir, stdin, args...)
	if cerr != nil {
		if startFailure(err) { // what the copy says is about the input
			return o, e, cerr
		}
		return
	}
	why := strings.TrimSpace(string(stderr))
	if why == "" {
		why = err.Error()
	}
	t.set(why)
	return o, e, nil
}

func (t *Tool) set(why string) {
	t.mu.Lock()
	was := t.broken
	t.broken = why
	t.mu.Unlock()
	if why != "" && was == "" {
		trace.Errorf("%s of Ubuntu does not work any more, using the copy that did: %s", t.Name, why)
	} else if why == "" && was != "" {
		log("%s of Ubuntu works again", t.Name)
	}
}

// Broken says why the copy is in use, or "".
func (t *Tool) Broken() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.broken
}

// startFailure reports whether the program did not even start properly.
func startFailure(err error) bool {
	var x *exec.ExitError
	return !errors.As(err, &x) || x.ExitCode() == 127 || x.ExitCode() == 126 || x.ExitCode() < 0
}

func output(c *exec.Cmd, stdin string) ([]byte, []byte, error) {
	var o, e bytes.Buffer
	c.Stdin, c.Stdout, c.Stderr = strings.NewReader(stdin), &o, &e
	err := c.Run()
	return o.Bytes(), e.Bytes(), err
}

// System runs the program of the system only.
func (t *Tool) System(ctx context.Context, stdin string, args ...string) (stdout, stderr []byte, err error) {
	return output(exec.CommandContext(ctx, t.Name, args...), stdin)
}

func (t *Tool) copy(ctx context.Context, dir, stdin string, args ...string) (stdout, stderr []byte, err error) {
	m, err := read(dir)
	if err != nil {
		return nil, nil, err
	}
	c := exec.CommandContext(ctx, filepath.Join(dir, m.Loader), append([]string{"--library-path", dir, filepath.Join(dir, t.Name)}, args...)...)
	c.Env = []string{"LC_ALL=C.UTF-8"} // nothing that leads back to the libraries of the system
	return output(c, stdin)
}

func read(dir string) (m manifest, err error) {
	b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err == nil {
		err = json.Unmarshal(b, &m)
	}
	if err == nil && (m.Loader == "" || m.Loader != filepath.Base(m.Loader)) {
		err = errors.New("damaged manifest")
	}
	return m, err
}

// Changed reports whether there is a copy, made of other files than the system has now.
func (t *Tool) Changed() bool {
	if t.Dir == "" {
		return false
	}
	m, err := read(t.Dir)
	if err != nil {
		return false
	}
	if p, err := exec.LookPath(t.Name); err != nil || m.Files[p] == "" {
		return true
	}
	for p, want := range m.Files {
		if t.hash(p) != want {
			return true
		}
	}
	return false
}

// ID changes when another program answers, whose output may look different.
func (t *Tool) ID() string {
	if t.Broken() != "" {
		return "copy"
	}
	p, _ := exec.LookPath(t.Name)
	s := []string{t.hash(p)}
	if m, err := read(t.Dir); err == nil {
		for p := range m.Files {
			s = append(s, t.hash(p))
		}
	}
	slices.Sort(s)
	h := sha256.Sum256([]byte(strings.Join(s, " ")))
	return hex.EncodeToString(h[:])
}

// hash reads a file only when it changed since the last time.
func (t *Tool) hash(p string) string {
	i, err := os.Stat(p)
	if err != nil {
		return ""
	}
	stat := fmt.Sprint(i.Size(), i.ModTime().UnixNano(), i.Sys())
	t.mu.Lock()
	defer t.mu.Unlock()
	if s := t.sums[p]; s.stat == stat {
		return s.hash
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	h := sha256.Sum256(b)
	if t.sums == nil {
		t.sums = map[string]sum{}
	}
	t.sums[p] = sum{stat, hex.EncodeToString(h[:])}
	return t.sums[p].hash
}

// Keep makes a new copy when the program of the system, which the caller has
// found to work, is another one than the copy. test tries the copy before it
// takes the place of the old one.
func (t *Tool) Keep(ctx context.Context, test ...string) error {
	if t.Dir == "" {
		return nil
	}
	if _, err := read(t.Dir); err == nil && !t.Changed() {
		return nil
	}
	p, err := exec.LookPath(t.Name)
	if err != nil {
		return err
	}
	loader, libs, err := libraries(p)
	if err != nil {
		return err
	}
	fresh, old := t.Dir+".new", t.Dir+".old"
	if err := errors.Join(os.RemoveAll(fresh), os.RemoveAll(old), os.MkdirAll(fresh, 0o755)); err != nil {
		return err
	}
	defer os.RemoveAll(fresh)
	m := manifest{filepath.Base(loader), map[string]string{}}
	for _, f := range append(libs, loader, p) {
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		name := filepath.Base(f)
		if f == p {
			name = t.Name
		}
		if err := snapshot.WriteFile(filepath.Join(fresh, name), b, 0o755); err != nil {
			return err
		}
		m.Files[f] = t.hash(f)
	}
	b, _ := json.MarshalIndent(m, "", " ")
	if err := snapshot.WriteFile(filepath.Join(fresh, "manifest.json"), b, 0o644); err != nil {
		return err
	}
	if _, e, err := t.copy(ctx, fresh, "", test...); err != nil {
		return fmt.Errorf("the new copy of %s does not work: %v %s", t.Name, err, bytes.TrimSpace(e))
	}
	if err := os.Rename(t.Dir, old); err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := os.Rename(fresh, t.Dir); err != nil {
		return errors.Join(err, os.Rename(old, t.Dir))
	}
	log("kept a copy of %s, which works, for when an update breaks it", t.Name)
	return os.RemoveAll(old)
}

// libraries finds what a program loads when it starts.
func libraries(p string) (loader string, libs []string, err error) {
	f, err := elf.Open(p)
	if err != nil {
		return "", nil, err
	}
	defer f.Close()
	for _, s := range f.Progs {
		if s.Type == elf.PT_INTERP {
			b := make([]byte, s.Filesz)
			if _, err := s.ReadAt(b, 0); err != nil {
				return "", nil, err
			}
			loader = strings.TrimRight(string(b), "\x00")
		}
	}
	if loader == "" {
		return "", nil, fmt.Errorf("%s names no loader", p)
	}
	b, err := exec.Command(loader, "--list", p).Output()
	if err != nil {
		return "", nil, fmt.Errorf("listing the libraries of %s: %w", p, err)
	}
	for _, l := range strings.Split(string(b), "\n") {
		if _, r, ok := strings.Cut(l, " => "); ok {
			if r, _, _ = strings.Cut(r, " ("); strings.HasPrefix(r, "/") && filepath.Base(r) != filepath.Base(loader) {
				libs = append(libs, r)
			}
		}
	}
	return loader, libs, nil
}
