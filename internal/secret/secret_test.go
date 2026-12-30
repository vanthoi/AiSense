package secret

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestSecret(t *testing.T) {
	defer Use(nil)
	if Seal("a", "x") != "x" {
		t.Error("changed without a key")
	}
	Use(bytes.Repeat([]byte{1}, 32))
	s := Seal("a", "hunter2-hunter2")
	if !Sealed(s) || strings.Contains(s, "hunter") || s != Seal("a", "hunter2-hunter2") || s == Seal("b", "hunter2-hunter2") || Seal("a", s) != s || Seal("a", "") != "" {
		t.Fatalf("bad seal %q", s)
	}
	if got, err := Open("a", s); err != nil || got != "hunter2-hunter2" {
		t.Error(got, err)
	}
	if got, err := Open("a", "plain"); err != nil || got != "plain" {
		t.Error(got, err)
	}
	for _, bad := range []string{s[:len(s)-2], prefix, prefix + "!!", s[:20] + "A" + s[21:]} {
		if bad == s {
			continue
		}
		if _, err := Open("a", bad); !errors.Is(err, ErrLocked) {
			t.Errorf("%q opened", bad)
		}
	}
	if _, err := Open("b", s); err == nil {
		t.Error("opened for another purpose")
	}
	Use(bytes.Repeat([]byte{2}, 32))
	if _, err := Open("a", s); !errors.Is(err, ErrLocked) {
		t.Error("opened with another key")
	}
}
