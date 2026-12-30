package web

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aisense/internal/ai"
	"aisense/internal/config"
	"aisense/internal/engine"
	"aisense/internal/netlog"
	"aisense/internal/plugin"
	"aisense/internal/secret"
	"aisense/internal/users"
)

type box struct {
	t   *testing.T
	url string
	srv *Server
	dir string
}

func machine(t *testing.T, ifs []config.Interface, extra func(*config.Config)) *box {
	d := t.TempDir()
	c := config.Default(ifs)
	c.Admin.User = "admin"
	c.Admin.PasswordHash, _ = users.Hash("admin-password")
	if extra != nil {
		extra(c)
	}
	b, _ := json.Marshal(c)
	p := engine.Paths{Config: filepath.Join(d, "c.json"), State: d, Dnsmasq: filepath.Join(d, "d"), Netplan: filepath.Join(d, "n"), PPPoE: filepath.Join(d, "p")}
	os.WriteFile(p.Config, b, 0o600)
	run := func(string, string, ...string) error { return nil }
	e, err := engine.New(p, run, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	l := &netlog.Store{}
	u, err := users.Open(filepath.Join(d, "users.json"), func() string { return "admin" })
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{Eng: e, Logs: l, AI: ai.New(e, l, filepath.Join(d, "ai.json")), Users: u,
		Offbox: NewOffbox(filepath.Join(d, "offbox")), Plugins: plugin.New(filepath.Join(d, "plugins"), filepath.Join(d, "run"), filepath.Join(d, "plugins.json"), "0.4.0", e, l, run)}
	h := httptest.NewTLSServer(s.Handler())
	t.Cleanup(h.Close)
	return &box{t, h.URL, s, d}
}

type client struct {
	*http.Client
	url string
}

func (b *box) login(user, pw string) (*client, int) {
	jar, _ := cookiejar.New(nil)
	c := &client{&http.Client{Jar: jar, Transport: httpClient(b)}, b.url}
	code, _ := c.do("POST", "login", map[string]string{"User": user, "Password": pw})
	return c, code
}

func httpClient(*box) http.RoundTripper {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.TLSClientConfig.InsecureSkipVerify = true
	return t
}

func (c *client) do(method, path string, in any) (int, string) {
	b, _ := json.Marshal(in)
	r, _ := http.NewRequest(method, c.url+"/api/"+path, bytes.NewReader(b))
	res, err := c.Do(r)
	if err != nil {
		return 0, err.Error()
	}
	defer res.Body.Close()
	out, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(out)
}

func want(t *testing.T, what string, code int) func(int, string) string {
	return func(got int, body string) string {
		t.Helper()
		if got != code {
			t.Errorf("%s: got %d %s", what, got, body)
		}
		return body
	}
}

var two = []config.Interface{{ID: "wan", Name: "WAN", Device: "wan0", MAC: "00:0c:29:00:00:01", Type: "wan", Mode: "dhcp"},
	{ID: "lan", Name: "LAN", Device: "lan0", MAC: "00:0c:29:00:00:02", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}}

func TestUsers(t *testing.T) {
	b := machine(t, two, nil)
	a, _ := b.login("admin", "admin-password")
	add := func(name, pw string, access ...string) (int, string) {
		return a.do("POST", "users", map[string]any{"name": name, "full_name": "Tr\u1ea7n V\u0103n A", "enabled": true, "access": access, "password": pw})
	}
	want(t, "viewer", 200)(add("viewer", "viewer-password", users.WebView))
	want(t, "boss", 200)(add("boss", "boss-password", users.WebAdmin))
	want(t, "service only", 200)(add("vpnonly", "vpnonly-password"))
	want(t, "duplicate", 400)(add("boss", "boss-password"))
	want(t, "built-in name", 400)(add("admin", "admin-password-2"))
	want(t, "bad name", 400)(add("../x", "long-enough-password"))
	want(t, "short password", 400)(add("short", "short"))
	want(t, "unknown right", 400)(add("odd", "long-enough-password", "root"))
	if l := want(t, "list", 200)(a.do("GET", "users", nil)); strings.Contains(l, "pbkdf2") {
		t.Error("hashes sent to the page")
	}
	for _, x := range [][2]string{{"viewer", "boss-password"}, {"vpnonly", "vpnonly-password"}, {"nobody", "x"}} {
		if _, code := b.login(x[0], x[1]); code != 401 {
			t.Errorf("%s logged in: %d", x[0], code)
		}
	}
	v, code := b.login("viewer", "viewer-password")
	if code != 200 {
		t.Fatal("viewer cannot log in")
	}
	if s := want(t, "view", 200)(v.do("GET", "state", nil)); !strings.Contains(s, `"user":{"name":"viewer","admin":false}`) {
		t.Error("identity missing")
	}
	if s := want(t, "own account", 200)(v.do("GET", "users", nil)); !strings.Contains(s, "viewer") || strings.Contains(s, "boss") || strings.Contains(s, "pbkdf2") {
		t.Errorf("a viewer sees: %s", s)
	}
	// Whatever is added later must be closed to viewers too.
	for _, x := range [][2]string{{"POST", "discard"}, {"POST", "apply"}, {"PUT", "config?rev=0"}, {"POST", "users"}, {"PUT", "users/viewer"}, {"DELETE", "users/boss"}, {"POST", "backup"}, {"POST", "restore"}, {"POST", "ai/key"}, {"POST", "ai/chat"}, {"POST", "plugins/install"}} {
		want(t, "viewer "+x[1], 403)(v.do(x[0], x[1], map[string]any{}))
	}
	want(t, "own password, wrong", 400)(v.do("POST", "password", map[string]string{"Old": "nope", "New": "viewer-password-2"}))
	want(t, "own password", 200)(v.do("POST", "password", map[string]string{"Old": "viewer-password", "New": "viewer-password-2"}))
	want(t, "signed out after it", 401)(v.do("GET", "state", nil))
	want(t, "others stay signed in", 200)(a.do("GET", "state", nil))
	boss, code := b.login("boss", "boss-password")
	want(t, "second admin", 200)(boss.do("POST", "discard", nil))
	want(t, "demote", 200)(a.do("PUT", "users/boss", map[string]any{"full_name": "", "enabled": false, "access": []string{users.WebAdmin}}))
	want(t, "signed out when disabled", 401)(boss.do("GET", "state", nil))
	if _, code = b.login("boss", "boss-password"); code != 401 {
		t.Error("disabled user logged in")
	}
	want(t, "remove", 200)(a.do("DELETE", "users/boss", nil))
	want(t, "remove twice", 400)(a.do("DELETE", "users/boss", nil))
}

// A dead firewall's backup must bring everything back on different hardware.
func TestBackupMovesToAnotherMachine(t *testing.T) {
	defer secret.Use(nil)
	secret.Use(bytes.Repeat([]byte{1}, 32))
	three := append([]config.Interface{}, two...)
	three[0].Mode, three[0].PPPoE = "pppoe", config.PPPoE{User: "isp", Password: "PPPSECRET"}
	three[1].Address = "10.7.0.1/24"
	three = append(three, config.Interface{ID: "opt1", Name: "Guests", Device: "opt1", MAC: "00:0c:29:00:00:03", Type: "lan", Mode: "static", Address: "10.8.0.1/24"})
	old := machine(t, three, func(c *config.Config) {
		r := config.Rule{Enabled: true, Action: "pass", Proto: "any", Src: "any", Dst: "any"}
		for _, x := range [][3]string{{"r1", "lan", "any"}, {"r2", "opt1", "any"}, {"r3", "lan", "opt1:net"}} {
			r.ID, r.Interface, r.Dst = x[0], x[1], x[2]
			c.Rules = append(c.Rules, r)
		}
	})
	a, _ := old.login("admin", "admin-password")
	want(t, "api key", 200)(a.do("POST", "ai/key", map[string]string{"Key": "sk-ant-APISECRET"}))
	want(t, "user", 200)(a.do("POST", "users", map[string]any{"name": "lan", "enabled": true, "access": []string{users.WebView}, "password": "lan-password"}))
	_, pkg, _, err := plugin.Pack("../../examples/plugin-hello", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := old.srv.Plugins.Restore(plugin.Backup{Archive: pkg, Enabled: true, Values: map[string]string{"threshold": "77"}}, nil); err != nil {
		t.Fatal(err)
	}
	want(t, "wrong admin password", 400)(a.do("POST", "backup", map[string]string{"Admin": "x", "Password": "backup-password"}))
	want(t, "short backup password", 400)(a.do("POST", "backup", map[string]string{"Admin": "admin-password", "Password": "short"}))
	file := want(t, "backup", 200)(a.do("POST", "backup", map[string]string{"Admin": "admin-password", "Password": "backup-password"}))
	for _, s := range []string{"PPPSECRET", "APISECRET", "10.7.0.1", "pbkdf2-sha256$", "lan-password"} {
		if strings.Contains(file, s) {
			t.Errorf("%q readable in the backup", s)
		}
	}

	// Another machine: its own key, cards, address, password; one card fewer.
	secret.Use(bytes.Repeat([]byte{2}, 32))
	ifs := append([]config.Interface{}, two...)
	ifs[0].MAC, ifs[1].MAC = "aa:0c:29:00:00:01", "aa:0c:29:00:00:02"
	b := machine(t, ifs, func(c *config.Config) { c.Admin.PasswordHash, _ = users.Hash("new-admin-password") })
	n, _ := b.login("admin", "new-admin-password")
	restore := func(f, pw string) (int, string) {
		return n.do("POST", "restore", map[string]string{"File": f, "Password": pw})
	}
	want(t, "wrong password", 400)(restore(file, "wrong-password"))
	want(t, "changed header", 400)(restore(strings.Replace(file, `"host":"`, `"host":"x`, 1), "backup-password"))
	want(t, "other file", 400)(restore("{}", "backup-password"))
	notes := want(t, "restore", 200)(restore(file, "backup-password"))
	for _, s := range []string{"no card for Guests", "2 rules", "00:0c:29:00:00:01", "10.7.0.1"} {
		if !strings.Contains(notes, s) {
			t.Errorf("notes lack %q: %s", s, notes)
		}
	}
	want(t, "apply", 200)(n.do("POST", "apply", nil))
	want(t, "confirm", 200)(n.do("POST", "confirm", nil))
	c, err := b.srv.Eng.Confirmed()
	if err != nil {
		t.Fatal(err)
	}
	w, l := c.Iface("wan"), c.Iface("lan")
	if w.PPPoE.Password != "PPPSECRET" || w.MAC != ifs[0].MAC || l.Address != "10.7.0.1/24" || l.MAC != ifs[1].MAC || len(c.Interfaces) != 2 {
		t.Errorf("%+v", c.Interfaces)
	}
	if _, keys, _ := b.srv.AI.Keys(); keys["claude"] != "sk-ant-APISECRET" || !b.srv.Users.Check("lan", "lan-password", users.WebView) {
		t.Error("API key or user lost")
	}
	if v := b.srv.Plugins.View(); len(v) != 1 || v[0].Values["threshold"] != "77" {
		t.Errorf("plugin: %+v", v)
	}
	if _, code := b.login("admin", "new-admin-password"); code != 200 {
		t.Error("the new machine's admin password changed")
	}
	filepath.WalkDir(b.dir, func(p string, d os.DirEntry, _ error) error {
		if x, err := os.ReadFile(p); err == nil && (bytes.Contains(x, []byte("PPPSECRET")) || bytes.Contains(x, []byte("APISECRET"))) {
			t.Errorf("readable secret in %s", p)
		}
		return nil
	})
	want(t, "restoring twice", 200)(restore(file, "backup-password"))
}
