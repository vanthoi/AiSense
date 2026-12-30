package engine

import (
	"errors"
	"fmt"
	"strconv"
	"syscall"
	"time"

	"aisense/internal/trace"
)

// A firewall runs for months with nobody looking. When its disk is nearly
// full, what can be had again or is only old goes by itself: downloaded
// packages, old logs and crash reports. Settings, backups, the copy for going
// back to the last version and the data of plugins are never touched.

const (
	diskNearlyFull = 90        // percent
	tidyAgain      = time.Hour // after the last time
	keepDays       = 30        // of old logs, when the settings name no time

	// Once a day, full or not: $1 is /var, $2 the days.
	ageScript = `find "$1/log" -xdev -path "$1/log/journal" -prune -o -type f \( -name '*.gz' -o -name '*.xz' -o -name '*.[0-9]' -o -name '*.old' \) -mtime "+$2" -exec rm -f {} +
[ -d "$1/crash" ] && find "$1/crash" -xdev -type f -mtime "+$2" -exec rm -f {} +
true`

	// $1 is /var.
	tidyScript = `apt-get clean
journalctl --rotate
journalctl --vacuum-size=200M
find "$1/log" -xdev -path "$1/log/journal" -prune -o -type f \( -name '*.gz' -o -name '*.xz' -o -name '*.[0-9]' -o -name '*.old' \) -exec rm -f {} +
[ -d "$1/crash" ] && find "$1/crash" -xdev -type f -exec rm -f {} +
true`
)

var diskFull = func(dir string) int { // percent in use, 0 when it cannot be told
	var st syscall.Statfs_t
	if syscall.Statfs(dir, &st) != nil || st.Blocks == 0 {
		return 0
	}
	used := st.Blocks - st.Bfree
	return int(used * 100 / (used + st.Bavail))
}

func fullest() int { return max(diskFull("/"), diskFull("/var/log"), diskFull("/var/cache")) }

// Tidy throws away old logs once a day, and makes room on a disk that is
// nearly full. days is how long the settings keep the log, 0 when unsaid.
// (The journal's own age limit is journald's work.)
func (e *Engine) Tidy(days int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	// Journald is empty in tests and try-outs, which must not clean this machine.
	if e.paths.Journald == "" {
		return
	}
	if days <= 0 {
		days = keepDays
	}
	if time.Since(e.aged) >= 24*time.Hour {
		e.aged = time.Now()
		if err := e.run("", "systemd-run", "--quiet", "--wait", "--collect", "/bin/sh", "-c", ageScript, "age", "/var", strconv.Itoa(days)); err != nil {
			trace.Errorf("old logs could not be removed: %v", err)
		}
	}
	before := fullest()
	if before < diskNearlyFull || time.Since(e.tidied) < tidyAgain {
		return
	}
	e.tidied = time.Now()
	// These folders cannot be written from here, so a unit of its own does it.
	if err := e.run("", "systemd-run", "--quiet", "--wait", "--collect", "/bin/sh", "-c", tidyScript, "tidy", "/var"); err != nil {
		trace.Errorf("the disk could not be cleaned: %v", err)
	}
	now := fullest()
	detail := fmt.Sprintf("%d%% full before, %d%% now.", before, now)
	if now >= diskNearlyFull {
		e.incident("The disk is still nearly full after cleaning", detail+" Make room, or use a larger disk.", errors.New("still full"))
		return
	}
	e.incident("The disk was nearly full: old logs and downloaded packages were removed", detail, nil)
}
