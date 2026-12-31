package engine

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"aisense/internal/compile"
	"aisense/internal/sysinfo"
	"aisense/internal/trace"
)

// Encrypted DNS that stops answering stops the whole network from opening pages
// by name. Unless the owner asked for "never in plain text", the same servers
// are then asked in the clear until they answer encrypted again. It is said on
// the web page and in the notifications for as long as it lasts.

// A line that fails for a moment changes nothing: encryption must have been
// silent for a while before it is given up, and plain DNS is kept for a while
// before going back, so a line that comes and goes does not switch each time.
const (
	dnsPatience = time.Minute
	dnsStay     = 5 * time.Minute
)

type dnsWatch struct {
	failing, since time.Time      // first look without an answer; when plain was taken
	key            string         // the servers asked
	fails          map[string]int // looks in a row without an encrypted answer
	bad, good      int            // looks in a row with none, and with one again
	plain          bool           // the names are asked in the clear for now
	out            []string
}

const (
	dnsPlainText = "Encrypted DNS is not answering. To keep the network working, names are asked in plain text for now: your provider can read them. AiSense goes back to encryption as soon as it answers."
	dnsDownText  = "Encrypted DNS is not answering, so devices cannot look up names. If the Internet itself works, the server does not support encryption or port 853 is blocked: turn encryption off, or choose another server, under Services, DNS Forwarder."
)

// DNSTrouble is what the last look found wrong with encrypted DNS.
func (e *Engine) DNSTrouble() []string {
	e.dnsMu.Lock()
	defer e.dnsMu.Unlock()
	return slices.Clone(e.dns.out)
}

// WatchDNS asks the servers over an encrypted connection now and then.
func (e *Engine) WatchDNS(ctx context.Context) {
	for {
		every := time.Minute
		if e.lookAtDNS(ctx) {
			every = 10 * time.Second // something is changing: look again soon
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(every):
		}
	}
}

func (e *Engine) lookAtDNS(ctx context.Context) (soon bool) {
	c, _ := e.Live()
	if !c.DNS.Encrypt {
		e.dnsMu.Lock()
		e.dns = dnsWatch{}
		e.dnsMu.Unlock()
		return false
	}
	probe := e.dnsProbe
	if probe == nil {
		probe = sysinfo.DNSProbes
	}
	enc := probe(ctx, c, true)
	answered := slices.ContainsFunc(enc, func(p sysinfo.Probe) bool { return p.OK })
	// Only worth it, and only safe to judge, when the same servers do answer in
	// the clear: with the Internet down neither way works.
	clear := !answered && !c.DNS.Strict && slices.ContainsFunc(probe(ctx, c, false), func(p sysinfo.Probe) bool { return p.OK })

	e.mu.Lock()
	defer e.mu.Unlock()
	live := e.running
	if e.trial != nil {
		live = e.trial
	}
	if live == nil || !live.DNS.Encrypt || live.DNS.Strict != c.DNS.Strict || strings.Join(live.DNS.Upstreams, " ") != strings.Join(c.DNS.Upstreams, " ") {
		return true // changed while we asked
	}
	e.dnsMu.Lock()
	defer e.dnsMu.Unlock()
	w, key := &e.dns, strings.Join(c.DNS.Upstreams, " ")
	if w.key != key {
		*w = dnsWatch{key: key, plain: w.plain, since: w.since}
	}
	if w.fails == nil {
		w.fails = map[string]int{}
	}
	silent := dnsSilent(enc, w.fails)
	now := time.Now()
	if e.Now != nil {
		now = e.Now()
	}
	if answered {
		w.bad, w.good, w.failing = 0, w.good+1, time.Time{}
	} else {
		w.bad, w.good = w.bad+1, 0
		if w.failing.IsZero() {
			w.failing = now
		}
	}
	switch {
	case !w.plain && clear && w.bad >= 2 && now.Sub(w.failing) >= dnsPatience:
		if err := e.writeResolved(compile.ResolvedPlain(c)); err != nil {
			trace.Warnf("asking DNS in plain text: %v", err)
		} else {
			w.plain, w.since = true, now
			trace.Warnf("encrypted DNS does not answer: asking in plain text for now")
		}
	case w.plain && (w.good >= 3 && now.Sub(w.since) >= dnsStay || c.DNS.Strict):
		if err := e.writeResolved(compile.Resolved(c)); err != nil {
			trace.Warnf("going back to encrypted DNS: %v", err)
		} else {
			w.plain = false
			trace.Detail("encrypted DNS answers again")
		}
	}
	switch {
	case w.plain:
		w.out = []string{dnsPlainText}
	case len(silent) == 0:
		w.out = nil
	case len(silent) == len(enc):
		w.out = []string{dnsDownText}
	default:
		w.out = nil
		for _, ip := range silent {
			w.out = append(w.out, fmt.Sprintf("DNS server %s does not answer over an encrypted connection. The other one still answers. Check it under Services, DNS Forwarder.", ip))
		}
	}
	return len(w.fails) > 0 || w.plain
}

// dnsSilent names the servers that did not answer twice in a row.
func dnsSilent(probes []sysinfo.Probe, fails map[string]int) (silent []string) {
	for _, p := range probes {
		if p.OK {
			delete(fails, p.Target)
		} else if fails[p.Target]++; fails[p.Target] >= 2 {
			silent = append(silent, p.Target)
		}
	}
	return silent
}

// writeResolved hands systemd-resolved new settings. e.mu is held.
func (e *Engine) writeResolved(rc string) error {
	var err error
	if rc == "" {
		err = os.Remove(e.paths.Resolved)
	} else {
		// systemd-resolved does not run as root and must be able to read it.
		err = WriteFile(e.paths.Resolved, []byte(rc), 0o644)
	}
	if err != nil {
		return err
	}
	return e.run("", "systemctl", "reload", "systemd-resolved")
}

// resetDNSPlain forgets that names were asked in the clear: new settings get
// encryption tried afresh.
func (e *Engine) resetDNSPlain() {
	e.dnsMu.Lock()
	defer e.dnsMu.Unlock()
	e.dns = dnsWatch{}
}

func (e *Engine) dnsInPlain() bool {
	e.dnsMu.Lock()
	defer e.dnsMu.Unlock()
	return e.dns.plain
}
