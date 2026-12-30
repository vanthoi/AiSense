package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteCatalog(t *testing.T) {
	dir := t.TempDir()
	_, b, _, err := Pack("../../plugins/ntopng", "")
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "ntopng-1.0.0"+packageSuffix), b, 0o644)
	if _, err := WriteCatalog(dir, "http://x"); err == nil {
		t.Error("plain http accepted")
	}
	if n, err := WriteCatalog(dir, "https://example.org/p/"); n != 1 || err != nil {
		t.Fatal(n, err)
	}
	var c catalog
	raw, _ := os.ReadFile(filepath.Join(dir, CatalogFile))
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	e := c.Plugins[0]
	if e.URL != "https://example.org/p/ntopng-1.0.0"+packageSuffix || e.SHA256 != sum(b) || len(e.Translations["vi"]) != 1 {
		t.Errorf("%+v", e)
	}
	if catalogURL("me/plugins") != "https://raw.githubusercontent.com/me/plugins/HEAD/plugins.json" {
		t.Error(catalogURL("me/plugins"))
	}
}

// What a list names is what gets installed, and nothing else.
func TestCatalog(t *testing.T) {
	pkg := good(nil)
	list := ""
	mux := http.NewServeMux()
	srv := httptest.NewTLSServer(mux)
	defer srv.Close()
	mux.HandleFunc("/plugins.json", func(w http.ResponseWriter, r *http.Request) {
		if list == "" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, list)
	})
	mux.HandleFunc("/demo.aisense.tar.gz", func(w http.ResponseWriter, _ *http.Request) { w.Write(pkg) })
	mux.HandleFunc("/demo.aisense.tar.gz.sha256", http.NotFound)
	m, _ := setup(t)
	m.fetch = fetcher{client: srv.Client()}
	m.Published = srv.URL + "/plugins.json"
	ctx := context.Background()
	if l, err := m.Catalog(ctx, ""); err != nil || len(l) != 0 {
		t.Fatal("nothing published:", l, err)
	}
	entry := func(id, digest, min string) string {
		return fmt.Sprintf(`{"id":%q,"name":"Demo","version":"1.0.0","description":"d","min_core":%q,"url":"%s/demo.aisense.tar.gz","sha256":%q}`, id, min, srv.URL, digest)
	}
	list = `{"plugins":[` + entry("demo", sum(pkg), "0.1.0") + "," + entry("later", sum(pkg), "99.0.0") + "," + entry("bad", "x", "0.1.0") + `]}`
	l, err := m.Catalog(ctx, "")
	if err != nil || len(l) != 1 || l[0].ID != "demo" {
		t.Fatal(l, err)
	}
	p, err := m.Choose(ctx, "", "demo")
	if err != nil || !p.Verified || !p.Official || p.Source != "catalog:"+m.Published {
		t.Fatal(p, err)
	}
	list = `{"plugins":[` + entry("demo", sum([]byte("other")), "0.1.0") + `]}`
	if _, err := m.Choose(ctx, "", "demo"); err == nil {
		t.Error("a package that differs from the list was accepted")
	}
	list = `{"plugins":[` + entry("another", sum(pkg), "0.1.0") + `]}`
	if _, err := m.Choose(ctx, "", "another"); err == nil {
		t.Error("another plugin than listed was accepted")
	}
}

// Every plugin here has its folder's name as id, so two can never share one and
// overwrite each other's package in the catalog.
func TestPluginFolders(t *testing.T) {
	dirs, _ := filepath.Glob("../../plugins/*/plugin.json")
	for _, f := range dirs {
		_, _, m, err := Pack(filepath.Dir(f), "")
		if err != nil {
			t.Fatal(f, err)
		}
		if m.ID != filepath.Base(filepath.Dir(f)) {
			t.Errorf("%s: the id %q differs from the folder's name", f, m.ID)
		}
	}
}
