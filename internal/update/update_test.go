package update

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheck(t *testing.T) {
	answer := `{"tag_name":"v0.22.0","html_url":"https://github.com/a/b/releases/tag/v0.22.0","url":"https://api.github.com/x"}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/a/b/releases/latest" {
			w.WriteHeader(404)
			return
		}
		io.WriteString(w, answer)
	}))
	defer srv.Close()
	t.Setenv("AISENSE_GITHUB_API", srv.URL)
	c := New("0.21.0")
	v := c.Check(context.Background(), "a/b")
	if !v.Reached || !v.Newer || v.Version != "0.22.0" || v.URL != "https://github.com/a/b/releases/tag/v0.22.0" {
		t.Fatalf("%+v", v)
	}
	answer = `{"tag_name":"v0.21.0","html_url":"javascript:alert(1)"}`
	if v = c.Check(context.Background(), "a/b"); v.Newer || v.URL != "" {
		t.Fatalf("%+v", v)
	}
	if v = c.Check(context.Background(), "a/none"); v.Reached || v.Newer || v.Version != "" {
		t.Fatalf("an unreachable server says nothing: %+v", v)
	}
	for there, want := range map[string]bool{"0.21.1": true, "1.0.0": true, "0.9.9": false, "0.21.0": false, "soon": false} {
		if newer(there, "0.21.0") != want {
			t.Error(there)
		}
	}
}

// A release can be installed from the page only with a package and its signature.
func TestPackage(t *testing.T) {
	asset := func(name string) string {
		return `{"name":"` + name + `","browser_download_url":"https://x/` + name + `"}`
	}
	assets := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"tag_name":"v2.0.0","assets":[`+assets+`]}`)
	}))
	defer srv.Close()
	t.Setenv("AISENSE_GITHUB_API", srv.URL)
	ask := func() Release { return New("1.0.0").Check(context.Background(), "a/b").Release }
	assets = asset("aisense-2.0.0-linux-amd64.tar.gz") + "," + asset("aisense-2.0.0-linux-amd64.tar.gz.sha256")
	if r := ask(); r.Package != "" || r.Signature != "" {
		t.Error("unsigned", r)
	}
	assets += "," + asset("aisense-2.0.0-linux-amd64.tar.gz.sig")
	if r := ask(); r.Package != "https://x/aisense-2.0.0-linux-amd64.tar.gz" || r.Signature != r.Package+".sig" {
		t.Error(r)
	}
}
