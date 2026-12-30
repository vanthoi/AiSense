package diag

import (
	"context"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"
)

func output(ctx context.Context, name string, args ...string) ([]string, error) {
	ctx, end := context.WithTimeout(ctx, 10*time.Second)
	defer end()
	b, err := exec.CommandContext(ctx, name, args...).Output()
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimRight(string(b), "\n"), "\n"), nil
}

// Sockets are the ports this machine listens on, and by which program.
func Sockets(ctx context.Context) ([]string, error) { return output(ctx, "ss", "-tulpn") }

// Ruleset is what the kernel's firewall holds now.
func Ruleset(ctx context.Context) ([]string, error) { return output(ctx, "nft", "list", "ruleset") }

type Process struct {
	PID    int     `json:"pid"`
	Name   string  `json:"name"`
	Memory uint64  `json:"memory"`
	CPU    float64 `json:"cpu_seconds"` // used since it started
}

// parseStat reads /proc/<pid>/stat. The name is in brackets and may hold any
// character, so the fields are counted from the last bracket.
func parseStat(s string, page int) (Process, bool) {
	open, end := strings.IndexByte(s, '('), strings.LastIndexByte(s, ')')
	if open < 1 || end < open {
		return Process{}, false
	}
	pid, err := strconv.Atoi(strings.TrimSpace(s[:open]))
	f := strings.Fields(s[end+1:])
	if err != nil || len(f) < 22 {
		return Process{}, false
	}
	user, _ := strconv.ParseUint(f[11], 10, 64)
	system, _ := strconv.ParseUint(f[12], 10, 64)
	rss, _ := strconv.ParseUint(f[21], 10, 64)
	return Process{PID: pid, Name: s[open+1 : end], Memory: rss * uint64(page), CPU: float64(user+system) / 100}, true
}

// Processes are the programs that use memory, the largest first.
func Processes() []Process {
	out := []Process{}
	dirs, _ := os.ReadDir("/proc")
	for _, d := range dirs {
		if b, err := os.ReadFile("/proc/" + d.Name() + "/stat"); err == nil {
			if p, ok := parseStat(string(b), os.Getpagesize()); ok && p.Memory > 0 {
				out = append(out, p)
			}
		}
	}
	slices.SortFunc(out, func(a, b Process) int { return int(int64(b.Memory) - int64(a.Memory)) })
	return out[:min(len(out), 60)]
}
