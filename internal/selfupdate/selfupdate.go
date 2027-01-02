// Package selfupdate fetches a signed release of AiSense and hands it to
// update.sh, which installs it on trial and goes back when it does not work.
package selfupdate

import (
	"aisense/internal/snapshot"
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"aisense/internal/trace"
	"aisense/internal/update"
)

const (
	maxPackage  = 100 << 20
	maxUnpacked = 300 << 20
)

// Result is what update.sh says about the last update.
type Result struct {
	OK   bool   `json:"ok"`
	From string `json:"from"`
	To   string `json:"to"`
	Why  string `json:"why"`
	Time int64  `json:"time"`
}

// State is shown on the page of updates.
type State struct {
	Stage string  `json:"stage"`          // "", downloading, installing
	Step  int     `json:"step,omitempty"` // of installing: the 1 to 4 of update.sh
	Error string  `json:"error,omitempty"`
	Last  *Result `json:"last,omitempty"`
}

type Updater struct {
	Current string
	Dir     string // where packages are unpacked
	Result  string // written by update.sh
	LogFile string // what it did
	Running string // exists while update.sh installs
	Script  string // the installed update.sh
	// Start runs a command outside the limits of this service.
	Start func(name string, args ...string) error
	// Version asks a program which version it is.
	Version func(path string) (string, error)

	mu    sync.Mutex
	stage string
	err   string
}

func New(current, state string, start func(name string, args ...string) error) *Updater {
	return &Updater{Current: current, Dir: filepath.Join(state, "update"), Result: filepath.Join(state, "update-result.json"), LogFile: filepath.Join(state, "update.log"),
		Running: "/run/aisense-update.running", Script: "/usr/local/lib/aisense/update.sh", Start: start,
		Version: func(path string) (string, error) {
			ctx, end := context.WithTimeout(context.Background(), 30*time.Second)
			defer end()
			b, err := exec.CommandContext(ctx, path, "version").Output()
			return strings.TrimSpace(string(b)), err
		}}
}

func (u *Updater) State() State {
	u.mu.Lock()
	defer u.mu.Unlock()
	s := State{Stage: u.stage, Error: u.err}
	if _, err := os.Stat(u.Running); err == nil {
		s.Stage, s.Step = "installing", stepOf(u.Log())
	}
	var r Result
	if b, err := os.ReadFile(u.Result); err == nil && json.Unmarshal(b, &r) == nil {
		s.Last = &r
	}
	return s
}

// stepOf is the last step the log of update.sh has come to.
func stepOf(log string) int {
	for n := 4; n > 0; n-- {
		if strings.Contains(log, fmt.Sprintf(" step %d: ", n)) {
			return n
		}
	}
	return 0
}

// Log is what update.sh wrote about the last update, its end when it is long.
func (u *Updater) Log() string {
	b, err := os.ReadFile(u.LogFile)
	if err != nil {
		return ""
	}
	if len(b) > 200<<10 {
		b = b[len(b)-200<<10:]
	}
	return string(b)
}

// Failed returns the last update when it did not work, once: for telling the
// admin after the old version is back.
func (u *Updater) Failed() *Result {
	r := u.State().Last
	if r == nil || r.OK {
		return nil
	}
	seen := u.Result + ".told"
	stamp := fmt.Sprint(r.Time)
	if b, err := os.ReadFile(seen); err == nil && string(b) == stamp {
		return nil
	}
	if err := snapshot.WriteFile(seen, []byte(stamp), 0o600); err != nil {
		trace.Errorf("update: %v", err)
	}
	return r
}

// Install begins the update to r and returns at once.
// pppoe asks for the PPPoE services to be started again even when the new
// version did not change them.
func (u *Updater) Install(r update.Release, pppoe ...bool) error {
	if r.Package == "" {
		return errors.New("this release cannot be installed from here: it has no signed package")
	}
	if !update.Newer(r.Version, u.Current) {
		return errors.New("that version is not newer than the one installed")
	}
	if _, err := os.Stat(u.Script); err != nil {
		return errors.New("this installation cannot update itself: run install.sh of the new version once")
	}
	if u.State().Stage != "" {
		return errors.New("an update is already running")
	}
	u.mu.Lock()
	u.stage, u.err = "downloading", ""
	u.mu.Unlock()
	go func() {
		err := u.run(r, slices.Contains(pppoe, true))
		u.mu.Lock()
		defer u.mu.Unlock()
		// From here on update.sh tells, by its own files.
		u.stage = ""
		if err != nil {
			trace.Errorf("update to %s: %v", r.Version, err)
			u.err = err.Error()
		}
	}()
	return nil
}

func (u *Updater) run(r update.Release, pppoe bool) error {
	ctx, end := context.WithTimeout(context.Background(), 10*time.Minute)
	defer end()
	// Where it comes from stands in the log, which the page shows.
	note := fmt.Sprintf("%s downloading version %s from %s\n", time.Now().Format("2006-01-02 15:04:05"), r.Version, r.Package)
	if err := snapshot.WriteFile(u.LogFile, []byte(note), 0o600); err != nil {
		trace.Warnf("update log: %v", err)
	}
	sig, err := fetch(ctx, r.Signature, 4096)
	if err != nil {
		return fmt.Errorf("the signature could not be downloaded: %w", err)
	}
	pkg, err := fetch(ctx, r.Package, maxPackage)
	if err != nil {
		return fmt.Errorf("the package could not be downloaded: %w", err)
	}
	if !verify(pkg, sig) {
		return errors.New("the signature of the package is wrong, nothing was installed")
	}
	if err := os.RemoveAll(u.Dir); err != nil {
		return err
	}
	root, err := unpack(pkg, u.Dir)
	if err != nil {
		return fmt.Errorf("the package cannot be unpacked: %w", err)
	}
	// One package for every processor, see install.sh.
	if own := filepath.Join(root, "aisense."+runtime.GOARCH); exists(own) {
		if err := os.Rename(own, filepath.Join(root, "aisense")); err != nil {
			return err
		}
	}
	// An old package under a new number would bring back old faults.
	if v, err := u.Version(filepath.Join(root, "aisense")); err != nil || v != r.Version {
		return fmt.Errorf("the package holds version %q, not %s; nothing was installed", v, r.Version)
	}
	trace.Detail("installing version %s", r.Version)
	args := []string{"--quiet", "--collect", "--unit=aisense-update", "--setenv=AISENSE_FROM=" + r.Package}
	if pppoe {
		args = append(args, "--setenv=AISENSE_PPPOE_RESTART=1")
	}
	if err := u.Start("systemd-run", append(args, "/bin/sh", u.Script, "apply", root, "--yes")...); err != nil {
		return err
	}
	for range 50 { // until it says that it runs
		if _, err := os.Stat(u.Running); err == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	return nil
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func fetch(ctx context.Context, url string, max int64) ([]byte, error) {
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	r.Header.Set("User-Agent", "AiSense")
	a, err := http.DefaultClient.Do(r)
	if err != nil {
		return nil, err
	}
	defer a.Body.Close()
	if a.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the server answered %s", a.Status)
	}
	b, err := io.ReadAll(io.LimitReader(a.Body, max+1))
	if err == nil && int64(len(b)) > max {
		err = errors.New("the file is too large")
	}
	return b, err
}

// unpack writes the files of a package under dir and returns its one folder.
// Links and paths that leave dir are refused.
func unpack(pkg []byte, dir string) (string, error) {
	z, err := gzip.NewReader(bytes.NewReader(pkg))
	if err != nil {
		return "", err
	}
	top, left := "", int64(maxUnpacked)
	for t := tar.NewReader(z); ; {
		h, err := t.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
		name := filepath.Clean(h.Name)
		first, _, _ := strings.Cut(name, string(filepath.Separator))
		if !filepath.IsLocal(name) || first == "." || top != "" && first != top {
			return "", fmt.Errorf("unexpected path %q", h.Name)
		}
		top = first
		path := filepath.Join(dir, name)
		switch h.Typeflag {
		case tar.TypeDir:
			err = os.MkdirAll(path, 0o700)
		case tar.TypeReg:
			if left -= h.Size; left < 0 {
				return "", errors.New("too large")
			}
			if err = os.MkdirAll(filepath.Dir(path), 0o700); err == nil {
				err = writeNew(path, t, h.FileInfo().Mode().Perm()&0o755|0o600)
			}
		default:
			return "", fmt.Errorf("%q is not a plain file", h.Name)
		}
		if err != nil {
			return "", err
		}
	}
	if top == "" {
		return "", errors.New("it is empty")
	}
	return filepath.Join(dir, top), nil
}

func writeNew(path string, from io.Reader, mode os.FileMode) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, from)
	return errors.Join(err, f.Close())
}
