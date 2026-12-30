package web

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// Every page a warning sends its reader to exists in the web interface: an
// unknown name lands on the Overview without a word.
func TestAlertPagesExist(t *testing.T) {
	js, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	_, pages, _ := strings.Cut(string(js), "const pages = {")
	pages, _, _ = strings.Cut(pages, "\n};")
	src, err := os.ReadFile("alerts.go")
	if err != nil {
		t.Fatal(err)
	}
	// A page that became a tab is still opened by its old name.
	for _, m := range regexp.MustCompile(`if \(k === '([a-z]+)'\) \{ generalTab`).FindAllStringSubmatch(string(js), -1) {
		pages += " " + m[1] + ": ["
	}
	found := 0
	for _, m := range regexp.MustCompile(`(?:Page: |page(?:, ok)? :?= |": +)"([a-z]+)"(?:, true|,\n|\}|\n)`).FindAllStringSubmatch(string(src), -1) {
		found++
		if !regexp.MustCompile(`\b` + m[1] + `: \[`).MatchString(pages) {
			t.Errorf("no page %q in app.js", m[1])
		}
	}
	for _, p := range serious {
		if !regexp.MustCompile(`\b` + p + `: \[`).MatchString(pages) {
			t.Errorf("no page %q in app.js", p)
		}
	}
	if found < 8 {
		t.Errorf("only %d page names found in alerts.go", found)
	}
}
