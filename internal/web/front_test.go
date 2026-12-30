package web

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"aisense/internal/config"
)

// The two programs together, over a real socket.
func TestFront(t *testing.T) {
	b := machine(t, []config.Interface{
		{ID: "wan", Name: "WAN", Device: "wan0", MAC: "02:00:00:00:00:01", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Name: "LAN", Device: "lan0", MAC: "02:00:00:00:00:02", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}}, nil)
	sock := filepath.Join(t.TempDir(), "run", "core.sock")
	l, err := ListenCore(sock, os.Getenv("USER"))
	if err != nil {
		t.Fatal(err)
	}
	if i, _ := os.Stat(sock); i.Mode().Perm() != 0o660 {
		t.Errorf("mode of the socket: %v", i.Mode())
	}
	var seen *http.Request
	core := b.srv.Core(func() FrontInfo { return FrontInfo{Port: 8443} })
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.Clone(context.Background())
		core.ServeHTTP(w, r)
	})}
	go srv.Serve(l)
	f := Front{Socket: sock}
	if i, err := f.Info(context.Background()); err != nil || i.Port != 8443 {
		t.Fatal(i, err)
	}
	h := f.Handler()
	const home = "192.168.1.50:40000"
	send := func(method, path, addr, body string, head ...string) *httptest.ResponseRecorder {
		seen = nil
		r := httptest.NewRequest(method, "https://192.168.1.1:8443"+path, strings.NewReader(body))
		r.RemoteAddr = addr
		for k := 0; k < len(head); k += 2 {
			r.Header.Set(head[k], head[k+1])
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := send("GET", "/", home, ""); w.Code != 200 || !strings.Contains(w.Body.String(), "app.js") || seen != nil {
		t.Errorf("page: %d, core asked: %v", w.Code, seen != nil)
	}
	for _, p := range []string{"/front", "/api/../front", "/%66ront", "/api/%2e%2e/front", "//front"} {
		if w := send("GET", p, home, ""); strings.Contains(w.Body.String(), "8443,") || strings.Contains(w.Body.String(), `"Port"`) {
			t.Errorf("%s gives the settings of the front: %s", p, w.Body)
		}
	}
	if w := send("GET", "/api/state", home, ""); w.Code != 401 {
		t.Errorf("no session: %d", w.Code)
	}
	w := send("POST", "/api/login", home, `{"User":"admin","Password":"admin-password"}`)
	if w.Code != 200 || len(w.Result().Cookies()) != 1 {
		t.Fatalf("login: %d %s", w.Code, w.Body)
	}
	cookie := cookieName + "=" + w.Result().Cookies()[0].Value
	w = send("GET", "/api/users", home, "", "Cookie", "other=1; "+cookie, clientHeader, "10.0.0.1:1", "X-Forwarded-For", "10.0.0.1", "Upgrade", "x", "Connection", "Upgrade")
	if w.Code != 200 || len(w.Result().Header.Values("X-Ui")) != 1 || len(w.Result().Header.Values("Content-Security-Policy")) != 1 {
		t.Errorf("signed in: %d %v", w.Code, w.Result().Header)
	}
	if seen.Header.Get("Cookie") != cookie || seen.Header.Get(clientHeader) != home || seen.Header.Get("X-Forwarded-For") != "" || seen.Header.Get("Upgrade") != "" || seen.Host != "192.168.1.1:8443" {
		t.Errorf("sent to the core: %q %v", seen.Host, seen.Header)
	}
	// A page elsewhere, or another machine with the same cookie.
	if w := send("POST", "/api/discard", home, "", "Cookie", cookie, "Origin", "https://evil.example", "Sec-Fetch-Site", "cross-site"); w.Code != 403 {
		t.Errorf("cross-site: %d", w.Code)
	}
	if w := send("PATCH", "/api/users", home, "", "Cookie", cookie); w.Code != 405 || seen != nil {
		t.Errorf("method: %d", w.Code)
	}
	if w := send("PUT", "/api/config?rev=0", home, strings.Repeat("x", 1<<20+1), "Cookie", cookie); w.Code < 400 {
		t.Errorf("large request: %d", w.Code)
	}
	if w := send("GET", "/api/users", "192.168.1.66:1", "", "Cookie", cookie, clientHeader, home); w.Code != 401 {
		t.Errorf("copied cookie: %d", w.Code)
	}
	// Straight to the core, without saying for whom.
	r, _ := http.NewRequest("GET", "http://core/api/state", nil)
	a, err := f.transport().RoundTrip(r)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := io.ReadAll(a.Body); a.StatusCode != 400 {
		t.Errorf("%d %s", a.StatusCode, b)
	}
	srv.Close()
	if w := send("GET", "/api/state", home, ""); w.Code != 503 {
		t.Errorf("core is gone: %d", w.Code)
	}
	if w := send("GET", "/", home, ""); w.Code != 200 {
		t.Errorf("page without the core: %d", w.Code)
	}
}

// The port changes, then the core is replaced by another version.
func TestFrontFollows(t *testing.T) {
	b := machine(t, []config.Interface{
		{ID: "wan", Name: "WAN", Device: "wan0", MAC: "02:00:00:00:00:01", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Name: "LAN", Device: "lan0", MAC: "02:00:00:00:00:02", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}}, nil)
	cert, key, err := Certificate(t.TempDir(), "aisense")
	if err != nil {
		t.Fatal(err)
	}
	free := func() int {
		l, err := net.Listen("tcp", ":0")
		if err != nil {
			t.Fatal(err)
		}
		defer l.Close()
		return l.Addr().(*net.TCPAddr).Port
	}
	var info atomic.Value
	one, two := free(), free()
	info.Store(FrontInfo{one, cert, key, "a"})
	sock := filepath.Join(t.TempDir(), "core.sock")
	l, err := ListenCore(sock, os.Getenv("USER"))
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: b.srv.Core(func() FrontInfo { return info.Load().(FrontInfo) })}
	go srv.Serve(l)
	defer srv.Close()
	ports, done := make(chan int, 4), make(chan error, 1)
	go func() { done <- Front{Socket: sock}.Run(context.Background(), func(p int) { ports <- p }) }()
	if p := <-ports; p != one {
		t.Fatal(p)
	}
	info.Store(FrontInfo{two, cert, key, "a"})
	if p := <-ports; p != two {
		t.Fatal(p)
	}
	info.Store(FrontInfo{two, cert, key, "b"})
	select {
	case err := <-done:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(9 * time.Second):
		t.Error("the front keeps running after an update")
	}
}

func TestInstallWiFiWithoutInternet(t *testing.T) {
	b := machine(t, []config.Interface{
		{ID: "wan", Name: "WAN", Device: "wan0", MAC: "02:00:00:00:00:01", Type: "wan", Mode: "dhcp"},
		{ID: "lan", Name: "LAN", Device: "lan0", MAC: "02:00:00:00:00:02", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}}, nil)
	b.srv.Eng.Hostapd = func() bool { return false }
	defer func(a func(time.Duration, string, string, ...string) error, o func(context.Context) bool, u func(string) bool) {
		aptRun, online, fromUbuntu = a, o, u
	}(aptRun, online, fromUbuntu)
	var ran []string
	broken := ""
	aptRun = func(_ time.Duration, _, _ string, args ...string) error {
		s := strings.Join(args, " ")
		ran = append(ran, s[strings.Index(s, "Timeout=15")+11:])
		if broken != "" && strings.Contains(s, broken) {
			return io.ErrUnexpectedEOF
		}
		return nil
	}
	fromUbuntu = func(string) bool { return true }
	for _, x := range []struct {
		on     bool
		broken string
		steps  int
		says   string
	}{{false, "", 0, "no Internet"}, {true, "--download-only", 2, "could not be downloaded"}, {true, "", 3, ""}} {
		ran, broken = nil, x.broken
		online = func(context.Context) bool { return x.on }
		r := httptest.NewRequest("POST", "/api/wifi/install", nil)
		r = r.WithContext(context.WithValue(r.Context(), identityKey{}, identity{"admin", true}))
		_, err := b.srv.installWiFi(r)
		if len(ran) != x.steps || (err == nil) != (x.says == "") || err != nil && !strings.Contains(err.Error(), x.says) {
			t.Errorf("%+v: %v %q", x, err, ran)
		}
	}
}
