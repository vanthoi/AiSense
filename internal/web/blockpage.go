package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"aisense/internal/config"
	"aisense/internal/i18n"
	"aisense/internal/trace"
)

// What the block page shows. The firewall sends here what goes to
// config.BlockIP on port 80, so the request still names the site it wanted.

type blockedBy struct{ List, Group string }

var blockGroups = map[string]string{"ads": "Ads", "tracking": "Tracking", "malware": "Malware", "attack": "Attacks", "spam": "Spam", "family": "Adult and gambling"}

func (f Front) why(ctx context.Context, name string) (b blockedBy) {
	r, err := http.NewRequestWithContext(ctx, "GET", "http://core/blocked?name="+url.QueryEscape(name), nil)
	if err != nil {
		return b
	}
	a, err := f.transport().RoundTrip(r)
	if err != nil {
		return b // the page still says that it is blocked
	}
	defer a.Body.Close()
	json.NewDecoder(a.Body).Decode(&b)
	return b
}

// wants tells what the browser is after: "image", "other" or "page".
func wants(r *http.Request) string {
	switch ext := strings.ToLower(path.Ext(r.URL.Path)); {
	case r.Header.Get("Sec-Fetch-Dest") == "image", strings.HasPrefix(r.Header.Get("Accept"), "image/"):
		return "image"
	case ext == ".png" || ext == ".jpg" || ext == ".jpeg" || ext == ".gif" || ext == ".webp" || ext == ".svg" || ext == ".ico":
		return "image"
	// Only what is plainly a script or style sheet: an empty answer anywhere
	// else would leave a person with a blank page and no reason.
	case ext == ".js" || ext == ".css" || strings.HasPrefix(r.Header.Get("Accept"), "text/css"),
		r.Header.Get("Sec-Fetch-Dest") == "script" || r.Header.Get("Sec-Fetch-Dest") == "style":
		return "other"
	}
	return "page"
}

// blocked answers any request with the reason it was stopped.
func (f Front) blocked(w http.ResponseWriter, r *http.Request) {
	name := r.Host
	if h, _, err := net.SplitHostPort(name); err == nil {
		name = h
	}
	lang, _, _ := strings.Cut(r.Header.Get("Accept-Language"), ",")
	lang, _, _ = strings.Cut(lang, "-")
	if lang != "vi" {
		lang = "en"
	}
	say := func(s string) string { return i18n.In(lang, s) }
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	kind := wants(r)
	if kind == "other" { // a script or style sheet: empty, so the page goes on
		switch strings.ToLower(path.Ext(r.URL.Path)) {
		case ".js":
			h.Set("Content-Type", "text/javascript")
		case ".css":
			h.Set("Content-Type", "text/css")
		default:
			h.Set("Content-Type", "text/plain")
		}
		return
	}
	why := f.why(r.Context(), name)
	list := why.List
	if list == "" {
		list = say("Your own entries")
	}
	reason := say("List") + ": " + list
	if g := blockGroups[why.Group]; g != "" {
		reason += " (" + say(g) + ")"
	}
	if kind == "image" {
		h.Set("Content-Type", "image/svg+xml")
		fmt.Fprintf(w, `<svg xmlns="http://www.w3.org/2000/svg" width="300" height="100" viewBox="0 0 300 100"><title>%[1]s: %[2]s</title><rect width="300" height="100" fill="#eef2f1"/><g font-family="sans-serif" text-anchor="middle" fill="#3b4b47"><text x="150" y="40" font-size="16" font-weight="bold">%[1]s</text><text x="150" y="64" font-size="12">%[2]s</text><text x="150" y="82" font-size="11">%[3]s</text></g></svg>`,
			html.EscapeString(say("Blocked by AiSense")), html.EscapeString(reason), html.EscapeString(name))
		return
	}
	h.Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!doctype html><html lang="%s"><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>%s</title>
<style>body{font:16px/1.6 system-ui,sans-serif;max-width:34em;margin:8vh auto;padding:0 20px;color-scheme:light dark}h1{font-size:22px}code{overflow-wrap:anywhere}</style>
<h1>%s</h1><p><code>%s</code></p><p>%s</p><p>%s</p></html>`,
		lang, html.EscapeString(say("Blocked by AiSense")), html.EscapeString(say("Blocked by AiSense")), html.EscapeString(name), html.EscapeString(reason),
		html.EscapeString(say("The network you are on does not allow this address. If you need it, ask the person who runs the network to allow it.")))
}

// blockPage listens until ctx ends. Without it blocked names still fail at
// once, so trouble here is only logged.
func (f Front) blockPage(ctx context.Context) {
	srv := &http.Server{Addr: ":" + strconv.Itoa(config.BlockPort), Handler: http.HandlerFunc(f.blocked),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 10 * time.Second, MaxHeaderBytes: 16 << 10}
	stop := context.AfterFunc(ctx, func() { srv.Close() })
	defer stop()
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		trace.Warnf("the block page cannot be shown: %v", err)
	}
}
