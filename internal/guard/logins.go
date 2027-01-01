package guard

import (
	"bufio"
	"context"
	"fmt"
	"net/netip"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"aisense/internal/compile"
	"aisense/internal/config"
	"aisense/internal/engine"
	"aisense/internal/trace"
)

const (
	tallyFor = 10 * time.Minute // wrong passwords older than this are forgotten
	repeat   = 24 * time.Hour   // a second offence within this time costs twice as much
	longest  = 24 * time.Hour
)

// Logins counts wrong passwords per address, over SSH and the admin page
// together, and takes the right to sign in away from one that guesses. For a
// machine inside, that is all it loses: its Internet access goes on.
type Logins struct {
	Eng *engine.Engine

	mu   sync.Mutex
	from map[string]*tally
}

type tally struct {
	fails, bans int
	last, ban   time.Time
}

// Fail records a wrong password. where is "SSH" or "admin page".
func (l *Logins) Fail(ip, where string, now time.Time) {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return
	}
	zone := a.Zone()
	a = a.Unmap().WithZone("")
	if a.IsLoopback() {
		return
	}
	cfg, _ := l.Eng.Live()
	p := cfg.Protect.WithDefaults()
	if p.Disabled {
		return
	}
	inside := config.Private(a) || l.Eng.Inside(a)
	if a.IsLinkLocalUnicast() && a.Is6() {
		inside = !slices.ContainsFunc(cfg.WANs(), func(w config.Interface) bool { return zone == w.L3() })
	}
	who := l.Eng.Who(a)
	l.count(who, who.Addr().String(), where, p.AdminTries, inside, p, now)
	if a.Is6() && who.Bits() == 128 {
		// A machine can give itself new IPv6 addresses without end. When the
		// guesses of a whole network add up, nobody there may sign in over IPv6;
		// IPv4 is left for the others.
		n, _ := a.Prefix(64)
		l.count(n, n.String(), where, 4*p.AdminTries, inside, p, now)
	}
}

func (l *Logins) count(who netip.Prefix, name, where string, tries int, inside bool, p config.Protect, now time.Time) {
	l.mu.Lock()
	if l.from == nil {
		l.from = map[string]*tally{}
	}
	for k, t := range l.from {
		if now.Sub(t.last) > repeat {
			delete(l.from, k)
		}
	}
	key := who.String()
	t := l.from[key]
	if t == nil {
		t = &tally{}
		l.from[key] = t
	}
	if now.Sub(t.last) > tallyFor {
		t.fails = 0
	}
	t.fails, t.last = t.fails+1, now
	n := t.fails
	if n < tries {
		l.mu.Unlock()
		return
	}
	t.fails = 0
	set, d := compile.BanLogin, p.BanTime()
	if inside {
		set, d = compile.BanAdmin, time.Duration(p.AdminMinutes)*time.Minute
	}
	most := longest
	if inside { // your own machines: an hour at most
		most = time.Hour
	}
	d = min(d<<min(t.bans, 10), max(most, d))
	t.bans++
	l.mu.Unlock()

	target := who.Addr().String()
	if who.Addr().Is6() && who.Bits() == 64 {
		target = who.String()
	}
	if err := l.Eng.Ban(target, set, d); err != nil {
		trace.Errorf("address %s was not blocked: %v", target, err)
		return
	}
	trace.Warnf("attack protection: %s guessed passwords (%s), sign-in blocked for %s", target, where, d)
	if inside && !p.NoAlerts {
		l.Eng.Note("A machine inside your network guesses passwords", fmt.Sprintf("%s: %d wrong passwords (%s)", name, n, where), nil)
	}
}

// OK forgets the wrong passwords of an address that signed in or was unblocked.
func (l *Logins) OK(ip string) {
	a, err := netip.ParseAddr(strings.TrimSuffix(ip, "/64"))
	if err != nil {
		return
	}
	key := l.Eng.Who(a).String()
	l.mu.Lock()
	defer l.mu.Unlock()
	if t := l.from[key]; t != nil {
		t.fails = 0
	}
}

// The user name is chosen by the attacker and may contain " from 1.2.3.4 port",
// so only the end of the line, written by sshd itself, is believed.
var reSSH = regexp.MustCompile(`^(Failed|Accepted) (password|keyboard-interactive/pam) for .* from (\S+) port \d+ ssh2$`)

func (l *Logins) line(s string, now time.Time) {
	m := reSSH.FindStringSubmatch(s)
	if m == nil {
		return
	}
	if m[1] == "Failed" {
		l.Fail(m[3], "SSH", now)
	} else {
		l.OK(m[3])
	}
}

// Follow reads the journal of the SSH server.
func (l *Logins) Follow(ctx context.Context) {
	for ctx.Err() == nil {
		cmd := exec.CommandContext(ctx, "journalctl", "-f", "-n", "0", "-o", "cat", "-u", "ssh.service")
		out, err := cmd.StdoutPipe()
		if err == nil {
			err = cmd.Start()
		}
		if err == nil {
			for sc := bufio.NewScanner(out); sc.Scan(); {
				l.line(strings.TrimSpace(sc.Text()), time.Now())
			}
			cmd.Wait()
		}
		select {
		case <-ctx.Done():
		case <-time.After(3 * time.Second):
		}
	}
}
