package web

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBlockPage(t *testing.T) {
	f := Front{Socket: "/nonexistent"}
	for _, c := range []struct{ path, accept, typ, has string }{
		{"/", "text/html,*/*", "text/html", "ads.example"},
		{"/banner.gif", "*/*", "image/svg+xml", "<svg"},
		{"/x", "image/avif,*/*", "image/svg+xml", "<svg"},
		{"/a.js", "*/*", "text/javascript", ""},
		{"/", "*/*", "text/html", "ads.example"}, // curl and old browsers
	} {
		r := httptest.NewRequest("GET", c.path, nil)
		r.Host = "ads.example:80"
		r.Header.Set("Accept", c.accept)
		r.Header.Set("Accept-Language", "vi-VN,vi;q=0.9")
		w := httptest.NewRecorder()
		f.blocked(w, r)
		if !strings.HasPrefix(w.Header().Get("Content-Type"), c.typ) || !strings.Contains(w.Body.String(), c.has) {
			t.Error(c.path, w.Header().Get("Content-Type"), w.Body.String())
		}
		if c.typ == "text/html" && !strings.Contains(w.Body.String(), "B\u1ecb AiSense ch\u1eb7n") {
			t.Error("not in Vietnamese:", w.Body.String())
		}
	}
	r := httptest.NewRequest("GET", "/", nil)
	r.Host = "<script>"
	r.Header.Set("Accept", "text/html")
	w := httptest.NewRecorder()
	f.blocked(w, r)
	if strings.Contains(w.Body.String(), "<script>") {
		t.Error("not escaped")
	}
}
