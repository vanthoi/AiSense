package web

import (
	"os"
	"regexp"
	"testing"
)

// A button whose picture does not exist is there but cannot be seen: the
// delete buttons once asked for "trash" while the picture is called "del".
func TestIconsExist(t *testing.T) {
	b, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	set := regexp.MustCompile(`(?s)const icons = \{(.*?)\n\};`).FindStringSubmatch(src)
	if set == nil {
		t.Fatal("the icons are not where they were")
	}
	have := map[string]bool{}
	for _, m := range regexp.MustCompile(`([a-z]+): '`).FindAllStringSubmatch(set[1], -1) {
		have[m[1]] = true
	}
	used := regexp.MustCompile(`\b(?:icon|tool)\('([a-z-]+)'`).FindAllStringSubmatch(src, -1)
	if len(used) == 0 {
		t.Fatal("no icon is used")
	}
	for _, m := range used {
		if !have[m[1]] {
			t.Errorf("icon %q does not exist", m[1])
		}
	}
}
