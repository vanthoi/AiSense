package engine

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"aisense/internal/compile"
	"aisense/internal/config"
)

const (
	ubuntuSources = "sources.d/ubuntu-ntp-pools.sources"
	setAside      = ".off" // chrony reads only names that end in .sources
)

// put writes or removes a file and reports whether it changed.
func put(path, content string) (bool, error) {
	old, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	if content == "" {
		if err != nil {
			return false, nil
		}
		return true, os.Remove(path)
	}
	if string(old) == content {
		return false, nil
	}
	return true, WriteFile(path, []byte(content), 0o644) // chrony is not root
}

// clock sets the time zone and configures the time service. Files that are not
// ours are only touched while the settings ask for it.
func (e *Engine) clock(c, prev *config.Config) error {
	if z := c.Time.Zone; z != "" && e.paths.Localtime != "" && (prev == nil || prev.Time.Zone != z) {
		if now, _ := os.Readlink(e.paths.Localtime); !strings.HasSuffix(now, "zoneinfo/"+z) {
			e.step("time zone")
			if err := e.run("", "timedatectl", "set-timezone", z); err != nil {
				return fmt.Errorf("the time zone %s cannot be set: %w", z, err)
			}
		}
	}
	dir := e.paths.Chrony
	if dir == "" {
		return nil
	}
	servers, serve := compile.ChronyServers(c), compile.ChronyServe(c)
	if _, err := os.Stat(dir); err != nil {
		if servers == "" && serve == "" {
			return nil
		}
		return errors.New("the time service (chrony) is not installed")
	}
	restart, err := put(filepath.Join(dir, "conf.d", "aisense.conf"), serve)
	if err != nil {
		return err
	}
	reload, err := put(filepath.Join(dir, "sources.d", "aisense.sources"), servers)
	if err != nil {
		return err
	}
	// With servers of the admin's own, those of Ubuntu step aside.
	theirs := filepath.Join(dir, ubuntuSources)
	from, to := theirs+setAside, theirs
	if servers != "" {
		from, to = to, from
	}
	if _, err := os.Stat(from); err == nil {
		if err := os.Rename(from, to); err != nil {
			return err
		}
		reload = true
	}
	switch {
	case restart:
		e.step("time service")
		return e.run("", "systemctl", "restart", "chrony")
	case reload:
		e.step("time servers")
		// -u root: chronyc would otherwise change user, which the service may not.
		return e.run("", "chronyc", "-u", "root", "reload", "sources")
	}
	return nil
}

// TimeSource is a server the clock is compared with.
type TimeSource struct {
	Name    string  `json:"name"`
	Used    bool    `json:"used"`    // the one the clock follows
	Reached bool    `json:"reached"` // answered lately
	Offset  float64 `json:"offset"`  // seconds
}

// TimeState is the clock as the time service sees it.
type TimeState struct {
	Now     time.Time    `json:"now"`
	Zone    string       `json:"zone"`
	Synced  bool         `json:"synced"`
	Offset  float64      `json:"offset"` // seconds, of this machine against true time
	Sources []TimeSource `json:"sources"`
	Error   string       `json:"error,omitempty"`
}

// parseSources reads "chronyc -c -N sources".
func parseSources(out string) []TimeSource {
	l := []TimeSource{}
	for _, line := range strings.Split(out, "\n") {
		f := strings.Split(line, ",")
		if len(f) < 10 {
			continue
		}
		reach, _ := strconv.ParseUint(f[5], 8, 16)
		off, _ := strconv.ParseFloat(f[8], 64)
		l = append(l, TimeSource{Name: f[2], Used: f[1] == "*", Reached: reach != 0, Offset: off})
	}
	return l
}

// TimeStatus asks the time service how the clock is doing.
func (e *Engine) TimeStatus(ctx context.Context) TimeState {
	ctx, end := context.WithTimeout(ctx, 5*time.Second)
	defer end()
	s := TimeState{Now: time.Now(), Sources: []TimeSource{}}
	if l, err := os.Readlink(e.paths.Localtime); err == nil {
		_, s.Zone, _ = strings.Cut(l, "zoneinfo/")
	}
	ask := func(what string) string {
		b, err := exec.CommandContext(ctx, "chronyc", "-u", "root", "-c", "-N", what).Output()
		if err != nil {
			s.Error = "the time service does not answer"
		}
		return strings.TrimSpace(string(b))
	}
	// Reference ID, name, stratum, time, system time offset, ..., leap status.
	if f := strings.Split(ask("tracking"), ","); len(f) >= 14 {
		s.Offset, _ = strconv.ParseFloat(f[4], 64)
		s.Synced = f[13] != "Not synchronised"
	}
	s.Sources = parseSources(ask("sources"))
	return s
}
