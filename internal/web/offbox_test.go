package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"aisense/internal/config"
	"aisense/internal/update"
)

// A new version is told once, also after a restart.
func TestNewVersionToldOnce(t *testing.T) {
	releases := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`{"tag_name":"v9.0.0","html_url":"https://example.com/v9"}`))
	}))
	defer releases.Close()
	t.Setenv("AISENSE_GITHUB_API", releases.URL)
	b := machine(t, []config.Interface{{ID: "wan", Name: "WAN", Device: "wan0", Type: "wan", Mode: "dhcp"}, {ID: "lan", Name: "LAN", Device: "lan0", Type: "lan", Mode: "static", Address: "192.168.1.1/24"}}, nil)
	dir := filepath.Join(t.TempDir(), "offbox")
	b.srv.Offbox = NewOffbox(dir)
	b.srv.Releases = update.New("0.22.1")
	if v := b.srv.Releases.Check(context.Background(), "owner/project"); !v.Newer {
		t.Fatal("no new version found:", v)
	}
	told := func() (n int) {
		_, events := b.srv.gather(&watched{address: map[string]string{}})
		for _, e := range events {
			if strings.Contains(e.Text, "9.0.0") {
				n++
			}
		}
		return
	}
	if n := told(); n != 1 {
		t.Fatal("told", n, "times")
	}
	b.srv.Offbox = NewOffbox(dir)
	if n := told(); n != 0 {
		t.Fatal("told again", n)
	}
}
