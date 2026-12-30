package web

import (
	"aisense/internal/snapshot"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"time"

	"aisense/internal/diag"
	"aisense/internal/trace"
)

// What can go wrong with the machine itself, which the owner has to hear of
// while there is still time to act.

// Tests replace these.
var (
	mounts = "/proc/self/mountinfo"
	// kernelSays returns the last line of this start that matches.
	kernelSays = func(pattern string) string {
		l, err := trace.Read("-k", "-b", "-n", "1", "--grep", pattern)
		if err != nil || len(l) == 0 || strings.HasPrefix(l[len(l)-1].Text, "-- ") {
			return "" // journalctl also ends badly when nothing matches
		}
		return l[len(l)-1].Text
	}
	failedUnits = func() []byte {
		ctx, end := context.WithTimeout(context.Background(), 10*time.Second)
		defer end()
		b, _ := exec.CommandContext(ctx, "systemctl", "list-units", "--state=failed", "--plain", "--no-legend", "--no-pager").Output()
		return b
	}
	full = func(dir string) int { // percent in use, 0 when it cannot be told
		var st syscall.Statfs_t
		if syscall.Statfs(dir, &st) != nil || st.Blocks == 0 {
			return 0
		}
		used := st.Blocks - st.Bfree
		return int(used * 100 / (used + st.Bavail))
	}
)

const (
	diskErrors = `^(?!.*\b(fd|sr)[0-9]).*(I/O error|EXT4-fs error|XFS .*error|BTRFS error|Remounting filesystem read-only|critical medium error|nvme[0-9]+: I/O .*timeout)` // not an empty floppy or CD drive
	outOfMem   = `^Out of memory: Killed process`                                                                                                                           // not the limit of one service
)

// readOnly reports whether the file system of / itself has gone read-only, as
// Linux does after errors of the disk. The options of the mount do not tell:
// inside the sandbox of the service everything is mounted read-only. Those of
// the file system, after the " - " of mountinfo, do.
func readOnly() bool {
	b, _ := os.ReadFile(mounts)
	ro := false
	for _, l := range strings.Split(string(b), "\n") {
		before, after, ok := strings.Cut(l, " - ")
		if f, sup := strings.Fields(before), strings.Fields(after); ok && len(f) > 4 && f[4] == "/" && len(sup) > 2 { // the last one counts
			opts := strings.Split(sup[2], ",")
			ro = opts[0] == "ro" || slices.Contains(opts, "emergency_ro")
		}
	}
	return ro
}

// machineTrouble is what the last look found. Looking costs something and may
// be slow on a sick machine, so no page ever waits for it: an old answer is
// given while a new one is fetched.
func (s *Server) machineTrouble() []string {
	s.machineMu.Lock()
	defer s.machineMu.Unlock()
	if !s.looking && time.Since(s.machineAt) >= 2*time.Minute {
		s.looking = true
		go s.lookAtMachine()
	}
	return s.machine
}

func (s *Server) lookAtMachine() {
	s.machineMu.Lock()
	sick, keysAt := s.sick, s.keysAt
	s.machineMu.Unlock()
	if s.Eng != nil && time.Since(keysAt) >= 5*time.Minute {
		s.noteKeys(s.Eng.SSHD())
	}
	var out []string
	if readOnly() {
		out = append(out, "The disk can only be read now: Linux has locked it after errors. Nothing can be saved. Restart the machine, and replace the disk if it happens again.")
	}
	if needsReboot() {
		out = append(out, "Ubuntu needs a restart to finish an update. Restart the machine on the page Power when it suits you.")
	}
	if l := kernelSays(diskErrors); l != "" {
		out = append(out, fmt.Sprintf("Linux reports errors of the disk: %s. Save a backup of the settings now, and see Status, System Logs, Machine.", short(l)))
	}
	if l := kernelSays(outOfMem); l != "" {
		out = append(out, fmt.Sprintf("The memory ran out and a program was stopped: %s. Turn off a service that needs much memory.", short(l)))
	}
	for _, p := range []struct{ dir, text string }{
		{"/", "The disk is %d%% full. When it is full, settings and logs cannot be saved."},
		{"/boot", "The boot partition is %d%% full. Updates of Ubuntu will fail: remove old kernels with sudo apt autoremove."},
	} {
		if n := full(p.dir); n >= 90 {
			out = append(out, fmt.Sprintf(p.text, n))
		}
	}
	var units []string
	for _, l := range strings.Split(string(failedUnits()), "\n") {
		if f := strings.Fields(l); len(f) > 0 && !strings.HasPrefix(f[0], "run-") {
			units = append(units, f[0])
		}
	}
	if len(units) > 0 {
		out = append(out, fmt.Sprintf("Parts of the system failed to start: %s. See what one says with journalctl -u and its name.", strings.Join(units[:min(len(units), 5)], ", ")))
	}
	for _, d := range sick {
		out = append(out, fmt.Sprintf("The drive %s shows signs of failing. See Status, S.M.A.R.T., and save a backup of the settings.", d))
	}
	s.machineMu.Lock()
	defer s.machineMu.Unlock()
	s.machine, s.machineAt, s.looking = out, time.Now(), false
}

// noteDisks keeps what the last look at the drives found.
func (s *Server) noteDisks(disks []diag.Disk) {
	s.machineMu.Lock()
	defer s.machineMu.Unlock()
	s.sick = nil
	for _, d := range disks {
		if d.Health == "failing" || d.Health == "watch" {
			s.sick = append(s.sick, d.Name)
		}
	}
}

func short(l string) string {
	if len(l) > 160 {
		l = l[:160] + "…"
	}
	return strings.TrimRight(l, ". ")
}

// BootEvents tells of what happened while nobody could be told: the machine
// stopping without shutting down, and a start that needed the spare rules. It
// marks this start as running; call the returned function on a clean stop.
func (s *Server) BootEvents(marker, bootID, fallback string) func() {
	id, _ := os.ReadFile(bootID)
	now := strings.TrimSpace(string(id))
	if old, err := os.ReadFile(marker); err == nil && now != "" && strings.TrimSpace(string(old)) != now {
		s.Eng.Note("The machine stopped without shutting down", "power cut, hang or forced reset. See Status, System Logs, Machine.", errors.New("check the machine"))
	}
	if _, err := os.Stat(fallback); err == nil {
		os.Remove(fallback)
		s.Eng.Note("The firewall program failed at the start of the machine, a spare was used", "See journalctl -u aisense-firewall -b, and install AiSense again.", errors.New("install AiSense again"))
	}
	if err := snapshot.WriteFile(marker, []byte(now+"\n"), 0o600); err != nil {
		trace.Errorf("%v", err)
	}
	return func() { os.Remove(marker) }
}
