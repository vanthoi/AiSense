package engine

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"aisense/internal/config"
)

// The filter is there unless every question is to be recorded.
func TestQuietDNS(t *testing.T) {
	var ran []string
	e := &Engine{paths: Paths{DNSQuiet: filepath.Join(t.TempDir(), "d", "aisense.conf")}, run: func(_, name string, args ...string) error {
		ran = append(ran, name+" "+strings.Join(args, " "))
		return nil
	}}
	c := &config.Config{}
	if !e.quietDNS(c) || e.quietDNS(c) || len(ran) != 2 || !strings.HasPrefix(ran[0], "systemctl start systemd-journald@dnsmasq.socket") {
		t.Fatal("set once:", ran)
	}
	b, _ := os.ReadFile(e.paths.DNSQuiet)
	if !strings.Contains(string(b), "LogFilterPatterns=~^") {
		t.Fatal(string(b))
	}
	if !strings.Contains(string(b), "LogNamespace=dnsmasq") {
		t.Fatal(string(b))
	}
	// Recording every question lifts the filter; the log stays in memory.
	c.DNS.LogQueries = true
	if !e.quietDNS(c) || e.quietDNS(c) {
		t.Fatal("not lifted once")
	}
	if b, _ := os.ReadFile(e.paths.DNSQuiet); strings.Contains(string(b), "LogFilterPatterns") || !strings.Contains(string(b), "LogNamespace=dnsmasq") {
		t.Fatal(string(b))
	}
	// A place in memory that cannot be opened leaves the log on disk.
	c.DNS.LogQueries = false
	e.run = func(_, _ string, args ...string) error {
		if args[0] == "start" {
			return os.ErrPermission
		}
		return nil
	}
	if !e.quietDNS(c) || e.quietDNS(c) {
		t.Fatal("not set once without it")
	}
	if b, _ := os.ReadFile(e.paths.DNSQuiet); strings.Contains(string(b), "LogNamespace") || !strings.Contains(string(b), "LogFilterPatterns") {
		t.Fatal(string(b))
	}
	// Dropped: everything with the number of a question, except blocked names.
	// Go has no look-ahead, so the two halves are tried on their own.
	question, blocked := regexp.MustCompile(`^[0-9]+ [0-9a-fA-F.:]+/[0-9]+ `), regexp.MustCompile(`config \S+ is (NXDOMAIN|10\.10\.10\.1)$`)
	for line, kept := range map[string]bool{"1 192.168.1.5/5353 query[A] a.com from x": false, "2 fe80::1/53 config ads.com is NXDOMAIN": true, "DHCPACK(lan0) 192.168.1.9": true} {
		if (!question.MatchString(line) || blocked.MatchString(line)) != kept {
			t.Error(line)
		}
	}
}
