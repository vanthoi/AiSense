package web

import (
	"crypto/rand"
	"net"
	"net/http"
	"sync"
	"time"

	"aisense/internal/trace"
)

const (
	cookieName  = "__Host-aisense"
	idleTimeout = 30 * time.Minute
	maxAge      = 12 * time.Hour
	maxFails    = 5
	lockout     = 5 * time.Minute
)

type session struct {
	identity
	addr          string // where it signed in; a copied cookie is worthless elsewhere
	created, seen time.Time
}
type failure struct {
	n     int
	until time.Time
}

type auth struct {
	mu       sync.Mutex
	sessions map[string]*session
	fails    map[string]*failure
	hashing  sync.Mutex // one password check at a time bounds CPU use
}

func newAuth() *auth { return &auth{sessions: map[string]*session{}, fails: map[string]*failure{}} }

func clientIP(r *http.Request) string {
	h, _, _ := net.SplitHostPort(r.RemoteAddr)
	return h
}

func (a *auth) locked(ip string, limit int) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	for k, f := range a.fails {
		if time.Now().After(f.until) {
			delete(a.fails, k)
		}
	}
	f := a.fails[ip]
	return f != nil && f.n >= limit
}

func (a *auth) forgive(ip string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.fails, ip)
}

func (a *auth) fail(ip string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.fails[ip] == nil {
		a.fails[ip] = &failure{}
	}
	a.fails[ip].n++
	a.fails[ip].until = time.Now().Add(lockout)
}

func (a *auth) login(w http.ResponseWriter, ip, addr string, who identity) {
	tok := rand.Text() + rand.Text()
	now := time.Now()
	a.mu.Lock()
	delete(a.fails, ip)
	for k, s := range a.sessions {
		if expired(s) {
			delete(a.sessions, k)
		}
	}
	a.sessions[tok] = &session{who, addr, now, now}
	a.mu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: tok, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
}

func expired(s *session) bool {
	return time.Since(s.seen) > idleTimeout || time.Since(s.created) > maxAge
}

// valid checks the session. Background polling passes touch=false so an
// unattended page still times out.
func (a *auth) valid(r *http.Request, touch, roam bool) (identity, bool) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return identity{}, false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.sessions[c.Value]
	if s == nil || expired(s) {
		delete(a.sessions, c.Value)
		return identity{}, false
	}
	if ip := clientIP(r); ip != s.addr && !roam {
		// Either the admin moved to another network, or someone copied the
		// cookie. Ending the session is right for both.
		delete(a.sessions, c.Value)
		trace.Warnf("session of %s, signed in from %s, was used from %s and has been ended", s.Name, s.addr, ip)
		return identity{}, false
	}
	if touch {
		s.seen = time.Now()
	}
	return s.identity, true
}

func (a *auth) logout(r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		a.mu.Lock()
		delete(a.sessions, c.Value)
		a.mu.Unlock()
	}
}

func (a *auth) logoutUser(name string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for k, s := range a.sessions {
		if s.Name == name {
			delete(a.sessions, k)
		}
	}
}
