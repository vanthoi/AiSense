package plugin

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aisense/internal/config"
	"aisense/internal/engine"
	"aisense/internal/netlog"
)

func manifest(change func(m map[string]any)) string {
	m := map[string]any{"api": 1, "id": "demo", "name": "Demo", "version": "1.0.0", "min_core": "0.1.0", "description": "d", "author": "a",
		"permissions": []string{"config"}, "settings": []map[string]any{{"key": "token", "label": "T", "type": "password"}, {"key": "mode", "label": "M", "type": "select", "options": []string{"a", "b"}, "default": "a"}}}
	if change != nil {
		change(m)
	}
	b, _ := json.Marshal(m)
	return string(b)
}

func pack(files ...*tar.Header) []byte {
	var b bytes.Buffer
	gz := gzip.NewWriter(&b)
	tw := tar.NewWriter(gz)
	for _, f := range files {
		body := f.Linkname
		if f.Typeflag == tar.TypeReg {
			f.Size, f.Linkname = int64(len(body)), ""
		}
		tw.WriteHeader(f)
		if f.Typeflag == tar.TypeReg {
			io.WriteString(tw, body)
		}
	}
	tw.Close()
	gz.Close()
	return b.Bytes()
}

func file(name, body string, mode int64) *tar.Header {
	return &tar.Header{Typeflag: tar.TypeReg, Name: name, Linkname: body, Mode: mode}
}

func good(change func(m map[string]any), extra ...*tar.Header) []byte {
	return pack(append([]*tar.Header{file("plugin.json", manifest(change), 0o644), file("README.md", "x", 0o644), file("run", "#!/bin/sh\n", 0o4755)}, extra...)...)
}

func TestPackageRules(t *testing.T) {
	if _, err := inspect(good(nil)); err != nil {
		t.Fatal(err)
	}
	set := func(k string, v any) func(map[string]any) { return func(m map[string]any) { m[k] = v } }
	for name, b := range map[string][]byte{
		"escape":           good(nil, file("../x", "", 0o644)),
		"absolute":         good(nil, file("/etc/x", "", 0o644)),
		"symlink":          good(nil, &tar.Header{Typeflag: tar.TypeSymlink, Name: "l", Linkname: "/etc/shadow"}),
		"hard link":        good(nil, &tar.Header{Typeflag: tar.TypeLink, Name: "l", Linkname: "/etc/shadow"}),
		"device":           good(nil, &tar.Header{Typeflag: tar.TypeChar, Name: "d"}),
		"duplicate":        good(nil, file("run", "other", 0o755)),
		"no run":           pack(file("plugin.json", manifest(nil), 0o644), file("README.md", "x", 0o644)),
		"no readme":        pack(file("plugin.json", manifest(nil), 0o644), file("run", "x", 0o755)),
		"not executable":   pack(file("plugin.json", manifest(nil), 0o644), file("README.md", "x", 0o644), file("run", "x", 0o644)),
		"not an archive":   []byte("hello"),
		"bad id":           good(set("id", "../x")),
		"bad version":      good(set("version", "v1")),
		"no min_core":      good(set("min_core", "")),
		"max below min":    good(func(m map[string]any) { m["min_core"], m["max_core"] = "0.3.0", "0.2" }),
		"unknown field":    good(set("exec", "rm")),
		"unknown right":    good(set("permissions", []string{"root"})),
		"script homepage":  good(set("homepage", "javascript:alert(1)")),
		"bad setting type": good(set("settings", []map[string]any{{"key": "a", "label": "A", "type": "html"}})),
	} {
		if _, err := inspect(b); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestCompatible(t *testing.T) {
	for _, c := range []struct {
		core, min, max string
		api            int
		ok             bool
	}{
		{"0.1.0", "0.1.0", "", 1, true}, {"0.1.0", "0.2.0", "", 1, false}, {"0.2.9", "0.1.0", "0.2", 1, true}, {"0.3.0", "0.1.0", "0.2", 1, false},
		{"0.10.0", "0.9.0", "0.10", 1, true}, {"1.0.0", "0.1.0", "0", 1, false}, {"0.1.0", "0.1.0", "", 2, false}, {"dev", "9.0.0", "", 1, true},
	} {
		m := Manifest{API: c.api, MinCore: c.min, MaxCore: c.max}
		if err := m.Compatible(c.core); (err == nil) != c.ok {
			t.Errorf("%+v: %v", c, err)
		}
	}
}

type calls struct {
	list []string
	fail string
}

func (c *calls) run(_ string, name string, a ...string) error {
	s := name + " " + strings.Join(a, " ")
	c.list = append(c.list, s)
	if c.fail != "" && strings.HasPrefix(s, c.fail) {
		return errors.New("boom")
	}
	return nil
}

func setup(t *testing.T) (*Manager, *calls) {
	d := t.TempDir()
	cfg := config.Default([]config.Interface{
		{ID: "wan", Device: "wan0", Type: "wan", Mode: "pppoe", PPPoE: config.PPPoE{User: "ISPUSER", Password: "PPPSECRET"}},
		{ID: "lan", Device: "lan0", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}})
	cfg.Admin.PasswordHash = "SECRETHASH"
	b, _ := json.Marshal(cfg)
	p := engine.Paths{Config: filepath.Join(d, "c"), State: d, Dnsmasq: filepath.Join(d, "dns"), Netplan: filepath.Join(d, "n"), PPPoE: filepath.Join(d, "p")}
	if err := os.WriteFile(p.Config, b, 0o600); err != nil {
		t.Fatal(err)
	}
	e, err := engine.New(p, func(string, string, ...string) error { return nil }, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	c := &calls{}
	return New(filepath.Join(d, "plugins"), filepath.Join(d, "r"), filepath.Join(d, "plugins.json"), "0.1.0", e, &netlog.Store{}, c.run), c
}

func install(t *testing.T, m *Manager, b []byte) error {
	t.Helper()
	p, err := m.Upload(b)
	if err != nil {
		t.Fatal(err)
	}
	return m.Install(p.Token, nil)
}

func call(t *testing.T, m *Manager, method, path, body string) (int, string) {
	t.Helper()
	c := http.Client{Transport: &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return net.Dial("unix", filepath.Join(m.RunDir, "demo", "api.sock"))
	}}}
	r, _ := http.NewRequest(method, "http://x"+path, strings.NewReader(body))
	resp, err := c.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func TestLifecycle(t *testing.T) {
	m, c := setup(t)
	if err := install(t, m, good(nil)); err != nil {
		t.Fatal(err)
	}
	if i, err := os.Stat(filepath.Join(m.Dir, "demo", "run")); err != nil || i.Mode() != 0o755 {
		t.Fatalf("setuid bit kept or file missing: %v %v", i, err)
	}
	if c.list[len(c.list)-1] != "systemctl start aisense-plugin-iso@demo.service" {
		t.Fatalf("%q", c.list)
	}
	if err := m.SetValues("demo", map[string]string{"token": "TOPSECRET", "mode": "b"}); err != nil {
		t.Fatal(err)
	}
	if err := m.SetValues("demo", map[string]string{"token": "", "mode": "a"}); err != nil { // blank keeps the password
		t.Fatal(err)
	}
	if b, _ := json.Marshal(m.View()); strings.Contains(string(b), "TOPSECRET") {
		t.Error("plugin password sent to the browser")
	}
	if _, s := call(t, m, "GET", "/v1/settings", ""); !strings.Contains(s, "TOPSECRET") {
		t.Error("plugin does not get its own password:", s)
	}
	code, s := call(t, m, "GET", "/v1/config", "")
	if code != 200 || strings.Contains(s, "SECRET") || strings.Contains(s, "ISPUSER") {
		t.Errorf("config: %d %s", code, s)
	}
	for _, x := range []string{"GET /v1/logs", "GET /v1/status", "POST /v1/proposals"} {
		method, path, _ := strings.Cut(x, " ")
		if code, _ := call(t, m, method, path, "{}"); code != 403 {
			t.Errorf("%s allowed without permission: %d", x, code)
		}
	}
	if n := len(m.View()[0].Errors); n != 3 {
		t.Errorf("%d refused calls recorded, want 3", n)
	}
	if code, _ := call(t, m, "PUT", "/v1/page", `{"blocks":[{"type":"html","text":"<script>"}]}`); code != 400 {
		t.Error("unknown block type accepted")
	}
	if code, s := call(t, m, "PUT", "/v1/page", `{"blocks":[{"type":"table","columns":["a"],"rows":[["1"]]}]}`); code != 200 {
		t.Error(s)
	}

	// An update that cannot start is undone, with the old one running again.
	next := good(func(m map[string]any) {
		m["version"] = "2.0.0"
		m["permissions"] = []string{"config", "network"}
	})
	p, err := m.Upload(next)
	if err != nil || p.Current != "1.0.0" || len(p.Added) != 1 || p.Added[0] != "network" {
		t.Fatalf("%+v %v", p, err)
	}
	c.fail = "systemctl start aisense-plugin-net@demo"
	if err := m.Install(p.Token, nil); err == nil {
		t.Fatal("failed start reported as success")
	}
	if v := m.View()[0]; v.Manifest.Version != "1.0.0" || c.list[len(c.list)-1] != "systemctl start aisense-plugin-iso@demo.service" {
		t.Fatalf("not rolled back: %s %q", v.Manifest.Version, c.list)
	}
	if err := m.Install(p.Token, nil); err == nil {
		t.Error("a preview can be used twice")
	}
	c.fail = ""
	// Where it stopped stays readable.
	if l := m.InstallLog(); !strings.Contains(l, "  FAILED while starting the plugin") || !strings.Contains(l, "demo 2.0.0  (AiSense ") || !strings.Contains(l, "  installed\n") {
		t.Errorf("installation log: %q", l)
	}

	// A core update the plugin does not support stops it without removing it.
	b, _ := os.ReadFile(m.State)
	os.WriteFile(m.State, []byte(strings.Replace(string(b), `"min_core": "0.1.0"`, `"min_core": "0.1.0", "max_core": "0.1"`, 1)), 0o600)
	n := New(m.Dir, m.RunDir, m.State, "0.2.0", m.eng, m.logs, c.run)
	c.list = nil
	n.Start()
	if v := n.View()[0]; v.State != "blocked" || v.Reason == "" || strings.Contains(strings.Join(c.list, "|"), " start ") {
		t.Errorf("incompatible plugin not blocked: %+v %q", v, c.list)
	}
	if err := n.SetEnabled("demo", true); err == nil {
		t.Error("incompatible plugin can be turned on")
	}
	if err := m.Remove("demo"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(m.Dir, "demo")); !os.IsNotExist(err) || len(m.View()) != 0 {
		t.Error("not removed")
	}
}

func TestProposalNeedsApproval(t *testing.T) {
	m, _ := setup(t)
	if err := install(t, m, good(func(m map[string]any) { m["permissions"] = []string{"propose"} })); err != nil {
		t.Fatal(err)
	}
	body := `{"title":"t","explanation":"e","operations":[{"op":"add_rule","position":"top","rule":{"enabled":true,"interface":"wan","action":"block","proto":"any","src":"203.0.113.5","src_port":"","dst":"any","dst_port":"","log":false,"description":"d"}}]}`
	before := len(m.eng.Snapshot().Draft.Rules)
	code, s := call(t, m, "POST", "/v1/proposals", body)
	if code != 200 || len(m.eng.Snapshot().Draft.Rules) != before {
		t.Fatalf("%d %s", code, s)
	}
	for i := 1; i < maxOpen; i++ {
		call(t, m, "POST", "/v1/proposals", body)
	}
	if code, _ := call(t, m, "POST", "/v1/proposals", body); code == 200 {
		t.Error("no limit on open proposals")
	}
	if err := m.Decide(m.Proposals()[0].ID, true); err != nil || len(m.eng.Snapshot().Draft.Rules) != before+1 {
		t.Fatal(err)
	}
	if err := m.Decide(m.Proposals()[0].ID, true); err == nil {
		t.Error("approved twice")
	}
}

func TestFetch(t *testing.T) {
	pkg := good(nil)
	digest := sum(pkg)
	var assets, extra string
	mux := http.NewServeMux()
	srv := httptest.NewTLSServer(mux)
	defer srv.Close()
	mux.HandleFunc("/repos/o/r/releases/latest", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `{"assets":[%s]}`, assets)
	})
	mux.HandleFunc("/p.aisense.tar.gz", func(w http.ResponseWriter, _ *http.Request) { w.Write(pkg) })
	mux.HandleFunc("/p.aisense.tar.gz.sha256", func(w http.ResponseWriter, _ *http.Request) {
		if extra == "" {
			w.WriteHeader(404)
		}
		io.WriteString(w, extra)
	})
	f := fetcher{client: srv.Client(), github: srv.URL}
	asset := func(name, d string) string {
		return fmt.Sprintf(`{"name":%q,"browser_download_url":"%s/p.aisense.tar.gz","digest":%q}`, name, srv.URL, d)
	}
	get := func(src string) (bool, error) {
		_, _, ok, err := f.fetch(context.Background(), src)
		return ok, err
	}
	assets = asset("demo-1.0.0.aisense.tar.gz", "sha256:"+digest) + `,{"name":"source.zip"}`
	for _, src := range []string{"https://github.com/o/r", "github.com/o/r.git", "https://github.com/o/r/releases/latest"} {
		if ok, err := get(src); err != nil || !ok {
			t.Errorf("%s: %v %v", src, ok, err)
		}
	}
	assets = asset("demo-1.0.0.aisense.tar.gz", "sha256:"+strings.Repeat("0", 64))
	if _, err := get("https://github.com/o/r"); err == nil {
		t.Error("wrong digest accepted")
	}
	assets = asset("a.aisense.tar.gz", "") + "," + asset("b.aisense.tar.gz", "")
	if _, err := get("https://github.com/o/r"); err == nil {
		t.Error("ambiguous release accepted")
	}
	direct := srv.URL + "/p.aisense.tar.gz"
	if ok, err := get(direct); err != nil || ok {
		t.Errorf("no checksum: %v %v", ok, err)
	}
	extra = digest + "  p.aisense.tar.gz\n"
	if ok, err := get(direct); err != nil || !ok {
		t.Errorf("checksum file: %v %v", ok, err)
	}
	extra = strings.Repeat("0", 64)
	if _, err := get(direct); err == nil {
		t.Error("wrong checksum file accepted")
	}
	for _, src := range []string{"http://github.com/o/r", "file:///etc/passwd", "https://github.com/o", "https://github.com/o/r/issues", ""} {
		if _, err := get(src); err == nil {
			t.Errorf("%q accepted", src)
		}
	}
	// The real client must not reach into the network behind the firewall.
	if _, err := newFetcher().get(context.Background(), direct, 1<<20); err == nil || !strings.Contains(err.Error(), "internal network") {
		t.Error("internal address reachable:", err)
	}
}

// The example must always meet the standard it demonstrates.
func TestExample(t *testing.T) {
	name, b, m, err := Pack("../../examples/plugin-hello", "")
	if err != nil || name != "hello-1.1.0.aisense.tar.gz" {
		t.Fatal(name, err)
	}
	if err := m.Compatible("0.3.0"); err != nil {
		t.Error(err)
	}
	if _, err := Check(b); err != nil {
		t.Error(err)
	}
}
