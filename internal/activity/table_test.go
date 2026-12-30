package activity

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// The tables here are loaded and deleted on their own: one that had the name of
// a table of the firewall would take that one away.
func TestOwnTables(t *testing.T) {
	others, _ := filepath.Glob("../*/*.go")
	name := regexp.MustCompile(`inet aisense\w*`)
	for _, f := range others {
		if filepath.Base(filepath.Dir(f)) == "activity" {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range name.FindAllString(string(b), -1) {
			if x == Table || x == BlockTable {
				t.Errorf("%s uses the table %s", f, x)
			}
		}
	}
	if Table == BlockTable {
		t.Error("counting and blocking share a table")
	}
}
