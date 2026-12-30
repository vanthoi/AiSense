package update

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestNote(t *testing.T) {
	f := filepath.Join(t.TempDir(), "check.log")
	if WithChecks("old\n", Notes(f)) != "old\n" {
		t.Error("nothing checked yet")
	}
	for i := range keptChecks + 5 {
		Note(f, "check %d\nfailed", i)
	}
	l := strings.Split(strings.TrimRight(Notes(f), "\n"), "\n")
	if len(l) != keptChecks || !strings.HasSuffix(l[0], "check 5 failed") || !strings.HasSuffix(l[len(l)-1], "check 104 failed") {
		t.Error(len(l), l[0], l[len(l)-1])
	}
	s := WithChecks("step 1\n", Notes(f))
	newest, oldest, install := strings.Index(s, "check 104"), strings.Index(s, "check 5 "), strings.Index(s, "step 1")
	if newest < 0 || newest > oldest || oldest > install {
		t.Error(newest, oldest, install)
	}
}
