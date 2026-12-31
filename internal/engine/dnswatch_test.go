package engine

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"aisense/internal/config"
	"aisense/internal/sysinfo"
)

// Encrypted DNS that stops answering is asked in the clear until it is back,
// unless the owner said never.
func TestDNSFallback(t *testing.T) {
	for _, strict := range []bool{false, true} {
		e, _, p := start(t)
		c := e.Draft()
		c.DNS.Upstreams, c.DNS.Encrypt, c.DNS.Strict = []string{"1.1.1.1", "9.9.9.9"}, true, strict
		_, rev := e.Snapshot().Draft, e.Snapshot().Rev
		if err := e.SetDraft(c, rev); err != nil {
			t.Fatal(err)
		}
		if err := e.Apply(); err != nil {
			t.Fatal(err)
		}
		encrypted, plain := false, true // what answers
		e.dnsProbe = func(_ context.Context, _ *config.Config, tls bool) []sysinfo.Probe {
			ok := plain
			if tls {
				ok = encrypted
			}
			return []sysinfo.Probe{{Target: "1.1.1.1", OK: ok}, {Target: "9.9.9.9", OK: ok}}
		}
		has := func(s string) bool { b, _ := os.ReadFile(p.Resolved); return strings.Contains(string(b), s) }
		clock := time.Now()
		e.Now = func() time.Time { return clock }
		look := func() { clock = clock.Add(10 * time.Second); e.lookAtDNS(context.Background()) }
		looks := func(n int) {
			for range n {
				look()
			}
		}

		plain = false // the Internet is down: nothing to gain
		look()
		look()
		if !has("DNSOverTLS=yes") || len(e.DNSTrouble()) != 1 {
			t.Fatalf("strict %v, Internet down: %v", strict, e.DNSTrouble())
		}
		plain, encrypted = true, true
		look() // the count starts again
		encrypted = false
		looks(6) // under a minute: a short break changes nothing
		if !has("DNSOverTLS=yes") {
			t.Fatal("gave up encryption within a minute")
		}
		look()
		if strict {
			if !has("DNSOverTLS=yes") || e.DNSTrouble()[0] != dnsDownText {
				t.Fatalf("strict: %v", e.DNSTrouble())
			}
			continue
		}
		if !has("DNSOverTLS=no") || e.DNSTrouble()[0] != dnsPlainText {
			t.Fatalf("no fallback: %v", e.DNSTrouble())
		}
		encrypted = true
		looks(20)
		if !has("DNSOverTLS=no") {
			t.Fatal("went back within five minutes")
		}
		looks(10)
		if !has("DNSOverTLS=yes") || e.DNSTrouble() != nil {
			t.Fatalf("not encrypted again: %v", e.DNSTrouble())
		}
	}
}
