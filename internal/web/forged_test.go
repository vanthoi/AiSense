package web

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"aisense/internal/config"
)

// The admin may allow a session to go on from another address, but it still
// needs the cookie.
func TestRoaming(t *testing.T) {
	b := machine(t, []config.Interface{
		{ID: "wan", Name: "WAN", Device: "wan0", MAC: "02:00:00:00:00:01", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Name: "LAN", Device: "lan0", MAC: "02:00:00:00:00:02", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}},
		func(c *config.Config) { c.Web.Roam = true })
	h := b.srv.Handler()
	w := httptest.NewRecorder()
	b.srv.auth.login(w, "192.168.1.50", "192.168.1.50", identity{"admin", true})
	for cookie, want := range map[string]int{cookieName + "=" + w.Result().Cookies()[0].Value: 200, "": 401} {
		r := httptest.NewRequest("GET", "https://192.168.1.1:8443/api/users", nil)
		r.RemoteAddr = "10.8.0.2:5000"
		r.Header.Set("Cookie", cookie)
		w := httptest.NewRecorder()
		if h.ServeHTTP(w, r); w.Code != want {
			t.Errorf("got %d, want %d", w.Code, want)
		}
	}
}

// Requests sent straight to the server, as with curl: without signing in, with
// a made-up or old session, or copied from the admin's browser and sent again
// from another machine. None may do or reveal anything.
func TestForgedRequests(t *testing.T) {
	b := machine(t, []config.Interface{
		{ID: "wan", Name: "WAN", Device: "wan0", MAC: "02:00:00:00:00:01", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Name: "LAN", Device: "lan0", MAC: "02:00:00:00:00:02", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}}, nil)
	h := b.srv.Handler()
	send := func(method, path, addr, body string, head map[string]string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "https://192.168.1.1:8443"+path, strings.NewReader(body))
		r.RemoteAddr = addr
		for k, v := range head {
			r.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	const home, other = "192.168.1.50:40000", "192.168.1.66:40000"
	login := func() string {
		w := send("POST", "/api/login", home, `{"User":"admin","Password":"admin-password"}`, nil)
		if w.Code != 200 || len(w.Result().Cookies()) != 1 {
			t.Fatalf("login: %d %s", w.Code, w.Body)
		}
		c := w.Result().Cookies()[0]
		if !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteStrictMode {
			t.Errorf("weak cookie: %v", c)
		}
		return c.Name + "=" + c.Value
	}
	login() // the real way once; checking passwords is slow on purpose
	fresh := func() string {
		w := httptest.NewRecorder()
		b.srv.auth.login(w, "192.168.1.50", "192.168.1.50", identity{"admin", true})
		return cookieName + "=" + w.Result().Cookies()[0].Value
	}
	file := filepath.Join(b.dir, "c.json")
	before, _ := os.ReadFile(file)
	draft := b.srv.Eng.Snapshot().Rev
	evil := `{"version":1,"hostname":"stolen"}`
	refused := func(what string, code int, addr string, head func() map[string]string) {
		t.Helper()
		if len(b.srv.routes) < 30 {
			t.Fatalf("only %d routes", len(b.srv.routes))
		}
		for _, p := range b.srv.routes {
			method, path, _ := strings.Cut(p, " ")
			if code == 403 && method == "GET" {
				continue // reading across origins is stopped by the browser
			}
			path = regexp.MustCompile(`\{[^}]*\}`).ReplaceAllString(path, "x")
			if w := send(method, path+"?rev=0", addr, evil, head()); w.Code != code {
				t.Errorf("%s: %s got %d %s", what, p, w.Code, w.Body)
			}
		}
	}
	none := func() map[string]string { return nil }
	refused("no session", 401, other, none)
	refused("made-up session", 401, other, func() map[string]string {
		return map[string]string{"Cookie": cookieName + "=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"}
	})
	refused("password in the request", 401, other, func() map[string]string {
		return map[string]string{"Authorization": "Basic YWRtaW46YWRtaW4tcGFzc3dvcmQ=", "X-Forwarded-For": "127.0.0.1", "X-Real-IP": "192.168.1.1"}
	})
	refused("copied from another machine", 401, other, func() map[string]string { return map[string]string{"Cookie": fresh()} })
	refused("copied, pretending to be the first machine", 401, other, func() map[string]string {
		return map[string]string{"Cookie": fresh(), "X-Forwarded-For": "192.168.1.50", "X-Real-IP": "192.168.1.50", "Forwarded": "for=192.168.1.50"}
	})
	// A page on another site makes the admin's own browser send it.
	mine := fresh()
	refused("from another site", 403, home, func() map[string]string {
		return map[string]string{"Cookie": mine, "Origin": "https://evil.example", "Sec-Fetch-Site": "cross-site"}
	})
	refused("from another site, old browser", 403, home, func() map[string]string { return map[string]string{"Cookie": mine, "Origin": "https://evil.example"} })

	cookie := map[string]string{"Cookie": mine}
	if w := send("GET", "/api/state", home, "", cookie); w.Code != 200 {
		t.Errorf("the admin's own session must still work: %d", w.Code)
	}
	if send("GET", "/api/state", other, "", cookie); send("GET", "/api/state", home, "", cookie).Code != 401 {
		t.Error("a session used from two machines must end")
	}
	cookie["Cookie"] = fresh()
	send("POST", "/api/logout", home, "", cookie)
	refused("after signing out", 401, home, func() map[string]string { return cookie })
	cookie["Cookie"] = fresh()
	for _, s := range b.srv.auth.sessions {
		s.seen = time.Now().Add(-idleTimeout - time.Second)
	}
	if w := send("PUT", "/api/config?rev=0", home, evil, cookie); w.Code != 401 {
		t.Errorf("expired session: %d", w.Code)
	}
	if after, _ := os.ReadFile(file); !slices.Equal(before, after) || b.srv.Eng.Snapshot().Rev != draft {
		t.Error("a refused request changed the configuration")
	}
}
