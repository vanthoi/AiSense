package engine

// Who changed the rules: after every change the kernel names the program and
// its process, and "nft monitor" prints both. It also makes Audit look at once
// instead of within a minute.

import (
	"bufio"
	"context"
	"io"
	"os"
	"os/exec"
	"os/user"
	"regexp"
	"strings"
	"time"

	"aisense/internal/compile"
	"aisense/internal/trace"
)

var generation = regexp.MustCompile(`^# new generation \d+ by process (\d+) \((.*)\)`)

// WatchRules runs "nft monitor" until ctx ends.
func (e *Engine) WatchRules(ctx context.Context) {
	look := make(chan struct{}, 1)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-look:
			}
			time.Sleep(time.Second) // several commands in a row are one change
			e.Audit()
			// Something that keeps changing the rules must not keep us busy.
			time.Sleep(4 * time.Second)
		}
	}()
	for ctx.Err() == nil {
		cmd := exec.CommandContext(ctx, "nft", "monitor")
		out, err := cmd.StdoutPipe()
		if err == nil {
			err = cmd.Start()
		}
		if err == nil {
			e.follow(out, look)
			err = cmd.Wait()
		}
		if ctx.Err() == nil {
			trace.Detail("watching the rules stopped, starting again: %v", err)
			time.Sleep(10 * time.Second)
		}
	}
}

// follow notes who made each change of our table and asks for a look.
func (e *Engine) follow(out io.Reader, look chan<- struct{}) {
	ours := false
	s := bufio.NewScanner(out)
	s.Buffer(nil, 4<<20) // a whole set may stand on one line
	for s.Scan() {
		line := s.Text()
		if m := generation.FindStringSubmatch(line); m != nil {
			if ours {
				who := "program " + m[2] + ", process " + m[1] + loginOf(m[1])
				e.changer.Store(&who)
				select {
				case look <- struct{}{}:
				default:
				}
			}
			ours = false
		} else if touches(line) {
			ours = true
		}
	}
	io.Copy(io.Discard, out) // a line too long must not leave nft waiting
}

// touches says whether a line of the monitor is about our table. Addresses
// that come and go in the sets of attack protection are no change of the rules.
func touches(line string) bool {
	f := strings.Fields(line)
	for i := 1; i+1 < len(f); i++ {
		if f[i]+" "+f[i+1] == compile.Table {
			return !(f[1] == "element" && i+2 < len(f) && (strings.HasPrefix(f[i+2], "g_") || strings.HasPrefix(f[i+2], "zd_") || f[i+2] == "ips_gate"))
		}
	}
	return false
}

// loginOf names the person who signed in and started the process, when it is
// still running: a single nft command is mostly gone already.
func loginOf(pid string) string {
	b, err := os.ReadFile("/proc/" + pid + "/loginuid")
	if err != nil {
		return ""
	}
	u, err := user.LookupId(strings.TrimSpace(string(b)))
	if err != nil {
		return ""
	}
	return ", user " + u.Username
}
