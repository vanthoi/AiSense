package plugin

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestExtendedManifest(t *testing.T) {
	ok := Manifest{API: 1, ID: "x", Name: "X", Version: "1.0.0", MinCore: "0.22.0", Description: "d", Author: "a",
		Menu: "status", Icon: "chart", Packages: []string{"ntopng", "redis-server"}, MemoryMB: 1024, Permissions: []string{"capture"}}
	if err := ok.validate(); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*Manifest){
		"old core":         func(m *Manifest) { m.MinCore = "0.21.0" },
		"unknown menu":     func(m *Manifest) { m.Menu = "nowhere" },
		"unknown icon":     func(m *Manifest) { m.Icon = "<svg>" },
		"an option of apt": func(m *Manifest) { m.Packages = []string{"-oAPT::x=y"} },
		"apt removes":      func(m *Manifest) { m.Packages = []string{"openssh-server-"} },
		"a version":        func(m *Manifest) { m.Packages = []string{"ntopng=1"} },
		"too much memory":  func(m *Manifest) { m.MemoryMB = 1 << 20 },
	} {
		m := ok
		change(&m)
		if m.validate() == nil {
			t.Error("accepted:", name)
		}
	}
}

func TestPage(t *testing.T) {
	parse := func(s string) ([]byte, error) {
		return parsePage(httptest.NewRequest(http.MethodPut, "/v1/page", strings.NewReader(s)))
	}
	page, err := parse(`{"tabs":[{"title":"A","blocks":[{"type":"table","columns":["x"],"rows":[["1"]],"keys":["k1"],"actions":[{"id":"block","label":"Block"}]}]},
		{"title":"B","blocks":[{"type":"link","text":"Open","port":3000,"path":"/lua/index.lua"}]}]}`)
	if err != nil {
		t.Fatal(err)
	}
	if !offered(page, Action{ID: "block", Key: "k1"}) || offered(page, Action{ID: "block", Key: "k2"}) || offered(page, Action{ID: "other", Key: "k1"}) {
		t.Error("only what the page shows may be pressed")
	}
	for _, bad := range []string{`{}`, `{"blocks":[{"type":"text","text":"a"}],"tabs":[{"title":"A","blocks":[{"type":"text","text":"a"}]}]}`,
		`{"blocks":[{"type":"link","text":"x","port":80,"path":"//evil.example/"}]}`, `{"blocks":[{"type":"link","text":"x","port":80,"path":"@evil.example"}]}`,
		`{"blocks":[{"type":"table","columns":["x"],"rows":[["1"]],"actions":[{"id":"a","label":"A"}]}]}`} {
		if _, err := parse(bad); err == nil {
			t.Error("accepted:", bad)
		}
	}
}

func TestRepository(t *testing.T) {
	m := Manifest{API: 1, ID: "x", Name: "X", Version: "1.0.0", MinCore: "0.22.0", Description: "d", Author: "a", Packages: []string{"ntopng"},
		Repository: &Repository{URL: "https://packages.example.org/apt/{release}/", Paths: []string{"x64/", "all/"}, Key: "k.gpg"}}
	if err := m.validate(); err != nil {
		t.Fatal(err)
	}
	for name, r := range map[string]Repository{
		"plain http": {URL: "http://a.example/"}, "a second line": {URL: "https://a.example/x\nTrusted: yes/"}, "an option": {URL: "https://a.example/ trusted/"},
		"a user": {URL: "https://u@a.example/"}, "no slash": {URL: "https://a.example/x"},
		"a path upwards": {URL: "https://a.example/", Paths: []string{"../"}}, "two words": {URL: "https://a.example/", Paths: []string{"x y/"}},
	} {
		x := m
		r.Key = "k.gpg"
		x.Repository = &r
		if x.validate() == nil {
			t.Error("accepted:", name)
		}
	}
	for _, key := range []string{"../k.gpg", "a/k.gpg", "k"} {
		x := m
		x.Repository = &Repository{URL: m.Repository.URL, Key: key}
		if x.validate() == nil {
			t.Error("accepted key:", key)
		}
	}
}
