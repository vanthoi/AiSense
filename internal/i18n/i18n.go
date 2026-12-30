// Package i18n translates AiSense. English is the language of the source code:
// every message is written in English where it is produced, and each other
// language is one JSON file here that maps the English text to its
// translation, with {0}, {1}... for the parts that vary.
//
// Messages are translated when they are shown, not when they are made. Logs and
// the API therefore always speak English, and each browser picks its language.
package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

//go:embed *.json
var files embed.FS

// Languages maps a code to its own name. English needs no file.
var Languages = map[string]string{"en": "English", "vi": "Tiếng Việt"}

type pattern struct {
	re   *regexp.Regexp
	to   string
	size int // of the fixed text; the most specific pattern wins
}

type catalog struct {
	exact    map[string]string
	patterns []pattern
}

var (
	reHole  = regexp.MustCompile(`\{(\d)\}`)
	current *catalog // nil for English
)

// Entries returns the raw translations of a language.
func Entries(lang string) map[string]string {
	m := map[string]string{}
	if b, err := files.ReadFile(lang + ".json"); err == nil {
		if err := json.Unmarshal(b, &m); err != nil {
			panic(lang + ".json: " + err.Error())
		}
	}
	return m
}

func load(lang string) *catalog {
	c := &catalog{exact: Entries(lang)}
	for en, to := range c.exact {
		holes := reHole.FindAllStringIndex(en, -1)
		if holes == nil {
			continue
		}
		re, at, size := "(?s)^", 0, 0
		for _, h := range holes {
			re += regexp.QuoteMeta(en[at:h[0]]) + "(.*?)"
			size += h[0] - at
			at = h[1]
		}
		re += regexp.QuoteMeta(en[at:]) + "$"
		c.patterns = append(c.patterns, pattern{regexp.MustCompile(re), to, size + len(en) - at})
	}
	slices.SortFunc(c.patterns, func(a, b pattern) int {
		if a.size != b.size {
			return b.size - a.size
		}
		return strings.Compare(a.to, b.to)
	})
	return c
}

// Use selects the language of T for this process; used by the command line.
func Use(lang string) error {
	if Languages[lang] == "" {
		return fmt.Errorf("unknown language %q", lang)
	}
	current = nil
	if lang != "en" {
		current = load(lang)
	}
	return nil
}

func init() { Use(cmpOr(os.Getenv("AISENSE_LANG"), "en")) }

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// In translates s into lang, whatever the language of this machine is.
func In(lang, s string) string { return load(lang).translate(s) }

// T translates a finished message. Text it does not know comes back unchanged.
func T(s string) string {
	if current == nil {
		return s
	}
	return current.translate(s)
}

func (c *catalog) translate(s string) string {
	body := strings.TrimSpace(s)
	if body == "" {
		return s
	}
	at := strings.Index(s, body)
	return s[:at] + c.body(body) + s[at+len(body):]
}

func (c *catalog) body(s string) string {
	if to, ok := c.exact[s]; ok {
		return to
	}
	for _, p := range c.patterns {
		if m := p.re.FindStringSubmatch(s); m != nil {
			return reHole.ReplaceAllStringFunc(p.to, func(h string) string {
				i, _ := strconv.Atoi(h[1:2])
				return c.translate(m[i+1]) // a wrapped error is a message too
			})
		}
	}
	return s
}

// Script is the page's copy of every language.
func Script() []byte {
	all := map[string]any{}
	for l, name := range Languages {
		all[l] = map[string]any{"name": name, "text": Entries(l)}
	}
	b, err := json.Marshal(all)
	if err != nil {
		panic(err)
	}
	return []byte("'use strict';\nconst LANGUAGES = " + string(b) + ";\n")
}
