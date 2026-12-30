package web

import (
	"context"
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"

	"aisense/internal/authsrv"
	"aisense/internal/config"
	"aisense/internal/engine"
	"aisense/internal/i18n"
	"aisense/internal/trace"
	"aisense/internal/users"
)

// portalPage listens for the devices the captive portal holds back and hands
// their requests to the core, which knows who they are.
func (f Front) portalPage(ctx context.Context) {
	srv := &http.Server{Addr: ":" + strconv.Itoa(config.PortalPort), Handler: f.portalProxy(),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 40 * time.Second, IdleTimeout: 10 * time.Second, MaxHeaderBytes: 16 << 10}
	stop := context.AfterFunc(ctx, func() { srv.Close() })
	defer stop()
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		trace.Warnf("the captive portal page cannot be shown: %v", err)
	}
}

func (f Front) portalProxy() http.Handler {
	p := &httputil.ReverseProxy{
		Transport: f.transport(),
		Rewrite: func(r *httputil.ProxyRequest) {
			path := "/portal/"
			if r.In.Method == "POST" && (r.In.URL.Path == "/login" || r.In.URL.Path == "/logout") {
				path += r.In.URL.Path[1:]
			}
			r.Out.URL = &url.URL{Scheme: "http", Host: "core", Path: path}
			r.Out.Host = r.In.Host
			r.Out.Header = http.Header{}
			for _, h := range []string{"Accept-Language", "Content-Type", "Origin"} {
				if v := r.In.Header.Get(h); v != "" {
					r.Out.Header.Set(h, v)
				}
			}
			r.Out.Header.Set(clientHeader, r.In.RemoteAddr)
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, err error) {
			http.Error(w, "the firewall is starting, try again in a moment", http.StatusBadGateway)
		},
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = io.NopCloser(http.MaxBytesReader(w, r.Body, 4096))
		p.ServeHTTP(w, r)
	})
}

type portalView struct {
	Lang, Title, Terms, Error, Note string
	In                              bool
	Accept, Accounts, Vouchers      bool
	T                               func(string) string
}

// The built-in page and the parts a page of one's own puts in.
var portalHTML = template.Must(template.New("portal").Parse(`{{define "message"}}{{if .Error}}<p class="error" role="alert">{{.Error}}</p>{{end}}{{if .In}}<p class="note">{{.Note}}</p>{{end}}{{end}}
{{define "terms"}}{{if and .Terms (not .In)}}<p class="terms">{{.Terms}}</p>{{end}}{{end}}
{{define "forms"}}{{if .In}}<form class="logout" method="post" action="/logout"><button>{{call .T "Sign out"}}</button></form>
{{else}}{{if .Vouchers}}<form class="voucher" method="post" action="/login"><input type="hidden" name="how" value="voucher"><label>{{call .T "Voucher code"}}<input name="code" required autocapitalize="none" autocomplete="off"></label><button>{{call .T "Connect"}}</button></form>{{end}}
{{if .Accounts}}<form class="account" method="post" action="/login"><input type="hidden" name="how" value="account"><label>{{call .T "User name"}}<input name="user" required autocapitalize="none" autocomplete="username"></label><label>{{call .T "Password"}}<input type="password" name="password" required autocomplete="current-password"></label><button>{{call .T "Sign in"}}</button></form>{{end}}
{{if .Accept}}<form class="accept" method="post" action="/login"><input type="hidden" name="how" value="accept">{{if .Terms}}<label><input type="checkbox" name="agree" required> {{call .T "I accept these terms"}}</label>{{end}}<button>{{call .T "Connect to the Internet"}}</button></form>{{end}}{{end}}{{end}}<!doctype html><html lang="{{.Lang}}"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>{{.Title}}</title>
<style>body{font:16px/1.5 system-ui,sans-serif;max-width:24em;margin:6vh auto;padding:0 20px;color-scheme:light dark}h1{font-size:22px}
label{display:block;margin:10px 0}input:not([type=checkbox]),button{box-sizing:border-box;width:100%;font:inherit;padding:10px;border-radius:8px;border:1px solid #8888}
button{background:#0b6b5c;color:#fff;border:0;margin-top:6px}form{margin:0 0 26px;padding:0}.terms{white-space:pre-wrap;max-height:30vh;overflow:auto;border:1px solid #8884;border-radius:8px;padding:10px;font-size:14px}.error{color:#c0392b}</style>
<h1>{{.Title}}</h1>{{template "message" .}}{{template "terms" .}}{{template "forms" .}}
`))

// portalPageHTML writes the page: the built-in one, or the admin's own with the
// parts put where it names them. What is put in is not searched again, so a
// title or an error cannot bring in another part.
func portalPageHTML(w io.Writer, p config.Portal, v portalView) error {
	if !p.Custom {
		return portalHTML.Execute(w, v)
	}
	part := func(name string) string {
		var b strings.Builder
		if err := portalHTML.ExecuteTemplate(&b, name, v); err != nil {
			trace.Detail("captive portal page: %v", err)
		}
		return b.String()
	}
	_, err := strings.NewReplacer("{{title}}", template.HTMLEscapeString(v.Title), "{{terms}}", part("terms"), "{{message}}", part("message"), "{{forms}}", part("forms")).WriteString(w, p.HTML)
	return err
}

// The page may hold styles and pictures of its own, never a script.
const portalPolicy = "default-src 'none'; style-src 'unsafe-inline'; img-src data:; form-action 'self'"

func portalViewOf(p config.Portal, lang string) portalView {
	v := portalView{Lang: lang, Title: p.Title, Terms: p.Terms, Accept: p.Accept, Accounts: p.Accounts, Vouchers: p.Vouchers,
		T: func(x string) string { return i18n.In(lang, x) }}
	if v.Title == "" {
		v.Title = v.T("Internet access")
	}
	return v
}

func portalLang(r *http.Request) string {
	lang, _, _ := strings.Cut(r.Header.Get("Accept-Language"), ",")
	if lang, _, _ = strings.Cut(lang, "-"); lang == "vi" {
		return lang
	}
	return "en"
}

// portalPreview shows the admin the page as saved, before it is applied.
func (s *Server) portalPreview(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.auth.valid(r, true, s.live().Web.Roam); !ok {
		http.Error(w, "your session has expired", http.StatusUnauthorized)
		return
	}
	c := s.Eng.Draft()
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	if err := portalPageHTML(w, c.Portal, portalViewOf(c.Portal, portalLang(r))); err != nil {
		trace.Detail("captive portal preview: %v", err)
	}
}

// portal answers a device of a held network.
func (s *Server) portal(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Content-Security-Policy", portalPolicy)
	ap, err := netip.ParseAddrPort(r.Header.Get(clientHeader))
	if err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	ip := ap.Addr().Unmap().WithZone("").String()
	mac, iface, ok := s.Eng.Seen(ip)
	if !ok {
		http.NotFound(w, r) // only the held networks have a portal
		return
	}
	// One address for the page, whatever site the browser asked for.
	at, err := netip.ParsePrefix(iface.Address)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	own := net.JoinHostPort(at.Addr().String(), strconv.Itoa(config.PortalPort))
	if r.Host != own {
		http.Redirect(w, r, "http://"+own+"/", http.StatusFound)
		return
	}
	p := s.live().Portal
	v := portalViewOf(p, portalLang(r))
	if r.Method == "POST" {
		if o := r.Header.Get("Origin"); o != "" && o != "http://"+own {
			http.Error(w, "invalid request", http.StatusForbidden)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/logout") {
			if s.Eng.Dismiss(mac) == nil {
				log.Printf("captive portal: %s (%s) signed out", ip, mac)
			}
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		if err := s.portalLogin(r, p, engine.Guest{MAC: mac, IP: ip, Since: time.Now()}); err != nil {
			v.Error = v.T(err.Error())
		} else {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
	}
	if g, ok := s.Eng.Guest(mac); ok {
		v.In = true
		v.Note = strings.ReplaceAll(v.T("This device is connected until {0}."), "{0}", g.Until.Format("15:04 02/01/2006"))
	}
	h.Set("Content-Type", "text/html; charset=utf-8")
	if err := portalPageHTML(w, p, v); err != nil {
		trace.Detail("captive portal page: %v", err)
	}
}

// How many wrong passwords or codes a device may send before it waits.
const portalTries = 5

func (s *Server) portalLogin(r *http.Request, p config.Portal, g engine.Guest) error {
	if err := r.ParseForm(); err != nil {
		return errors.New("invalid request")
	}
	g.Until = time.Now().Add(time.Duration(p.Lasts()) * time.Hour)
	g.How = r.PostForm.Get("how")
	who := "portal " + g.MAC
	wrong := func(err error) error {
		s.auth.fail(who)
		trace.Warnf("captive portal: wrong sign-in from %s (%s)", g.IP, g.MAC)
		return err
	}
	if s.auth.locked(who, portalTries) {
		return errors.New("too many wrong attempts, try again in 5 minutes")
	}
	switch {
	case g.How == "accept" && p.Accept:
		if p.Terms != "" && r.PostForm.Get("agree") == "" {
			return errors.New("accept the terms first")
		}
		if err := s.Eng.Admit(g); err != nil {
			return err
		}
	case g.How == "voucher" && p.Vouchers:
		err := s.Eng.UseVoucher(r.PostForm.Get("code"), g)
		if errors.Is(err, engine.ErrVoucher) {
			return wrong(err)
		} else if err != nil {
			return err
		}
	case g.How == "account" && p.Accounts:
		g.Name = r.PostForm.Get("user")
		if !s.mayBrowse(g.Name, r.PostForm.Get("password")) {
			return wrong(errors.New("wrong user name or password"))
		}
		if err := s.Eng.Admit(g); err != nil {
			return err
		}
	default:
		return errors.New("invalid request")
	}
	s.auth.forgive(who)
	log.Printf("captive portal: %s (%s) signed in by %s %s", g.IP, g.MAC, g.How, g.Name)
	return nil
}

// mayBrowse checks a user of the guest network. As on the admin page an account
// kept here comes before one of a server.
func (s *Server) mayBrowse(name, password string) bool {
	if len(name) == 0 || len(name) > 128 || len(password) > 256 || strings.ContainsFunc(name, func(r rune) bool { return r <= ' ' || r == 0x7f }) {
		return false
	}
	// One at a time: guests must not take the processor, or slow the admin's sign-in.
	s.portalHashing.Lock()
	defer s.portalHashing.Unlock()
	if name == s.Eng.Admin().User {
		return false // the main account is not for guest networks
	}
	if _, local := s.Users.Get(name); local {
		return s.Users.Check(name, password, users.Portal)
	}
	ctx, end := context.WithTimeout(context.Background(), 8*time.Second)
	defer end()
	for _, a := range s.live().AuthServers {
		if a.Disabled || !a.Portal {
			continue
		}
		err := a.Server().Check(ctx, name, password)
		if err == nil {
			return true
		}
		if !errors.Is(err, authsrv.ErrRefused) {
			trace.Warnf("authentication server %s: %v", a.Name, err)
		}
	}
	return false
}

// portalRoutes is what the admin page shows and does.
func (s *Server) portalRoutes(api func(string, handler)) {
	api("GET /api/portal", func(r *http.Request) (any, error) {
		guests, vouchers := s.Eng.Portal()
		if !who(r).Admin { // a code is as good as a password
			vouchers = nil
			for i := range guests {
				if guests[i].How == "voucher" {
					guests[i].Name = ""
				}
			}
		}
		return map[string]any{"guests": guests, "vouchers": vouchers}, nil
	})
	api("POST /api/portal/vouchers", func(r *http.Request) (any, error) {
		var in struct {
			Count, Hours int
			Note         string
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			return nil, err
		}
		if err := s.Eng.MakeVouchers(in.Count, in.Hours, in.Note); err != nil {
			return nil, err
		}
		log.Printf("%d vouchers made by %s", in.Count, from(r))
		return true, nil
	})
	api("DELETE /api/portal/vouchers/{code}", func(r *http.Request) (any, error) {
		return true, s.Eng.RemoveVoucher(r.PathValue("code"))
	})
	api("DELETE /api/portal/guests/{mac}", func(r *http.Request) (any, error) {
		mac := r.PathValue("mac")
		if err := s.Eng.Dismiss(mac); err != nil {
			return nil, err
		}
		log.Printf("captive portal: %s signed out by %s", mac, from(r))
		return true, nil
	})
}
