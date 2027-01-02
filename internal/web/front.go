package web

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/netip"
	"net/url"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"aisense/internal/i18n"
	"aisense/internal/plugin"
	"aisense/internal/trace"
)

// The admin page runs as two programs. The front ("aisense web") listens on
// the network, speaks TLS and serves the page, without any rights on this
// machine. The core ("aisense serve") is root and is reached only through a
// Unix socket. The core checks the session of every request itself, so whoever
// takes over the front still has to sign in.

// clientHeader carries the address of the browser from the front to the core.
const clientHeader = "X-Aisense-Client"

// FrontInfo is what the front needs from the core, which alone can read the files.
type FrontInfo struct {
	Port      int
	Cert, Key []byte
	Program   string // identifies the program file the core runs
}

func (i FrontInfo) equal(o FrontInfo) bool {
	return i.Port == o.Port && i.Program == o.Program && string(i.Cert) == string(o.Cert) && string(i.Key) == string(o.Key)
}

// Program identifies the running program file.
var Program = sync.OnceValue(func() string {
	h := sha256.New()
	if f, err := os.Open("/proc/self/exe"); err == nil {
		defer f.Close()
		io.Copy(h, f)
	}
	return hex.EncodeToString(h.Sum(nil))
})

var errUpdated = errors.New("AiSense was updated")

// maxBody is the largest request the API takes at a path.
func maxBody(path string) int64 {
	if strings.HasSuffix(path, "/upload") {
		return plugin.MaxArchive
	} else if strings.HasSuffix(path, "/restore") {
		return 200 << 20 // plugins, encoded as text twice
	} else if strings.HasSuffix(path, "/import/pfsense") {
		return 32 << 20 // a config.xml with certificates, encoded as text
	}
	return 1 << 20
}

// Core is what the core answers on its socket: the API, and the settings of the front.
func (s *Server) Core(info func() FrontInfo) http.Handler {
	api := s.Handler()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /front", func(w http.ResponseWriter, _ *http.Request) { json.NewEncoder(w).Encode(info()) })
	mux.HandleFunc("GET /blocked", func(w http.ResponseWriter, r *http.Request) {
		list, group := s.Eng.Blocked(r.URL.Query().Get("name"))
		json.NewEncoder(w).Encode(blockedBy{list, group})
	})
	mux.HandleFunc("/portal/", s.portal)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		a := r.Header.Get(clientHeader)
		if _, err := netip.ParseAddrPort(a); err != nil {
			reply(w, nil, errors.New("invalid request"))
			return
		}
		r.RemoteAddr = a
		slow(w, r)
		api.ServeHTTP(w, r)
	})
	return mux
}

// ListenCore opens the socket of the core for root and for one other user.
func ListenCore(path, name string) (net.Listener, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	l, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	allowed := []uint32{uint32(os.Getuid())}
	gid := -1
	if u, err := user.Lookup(name); err != nil {
		log.Printf("WARNING: the admin page cannot be reached: %v", err)
	} else {
		uid, _ := strconv.Atoi(u.Uid)
		gid, _ = strconv.Atoi(u.Gid)
		allowed = append(allowed, uint32(uid))
	}
	if err := errors.Join(os.Chown(path, -1, gid), os.Chmod(path, 0o660)); err != nil {
		l.Close()
		return nil, err
	}
	return peers{l, allowed}, nil
}

// peers drops connections of any other user.
type peers struct {
	net.Listener
	uids []uint32
}

func (p peers) Accept() (net.Conn, error) {
	for {
		c, err := p.Listener.Accept()
		if err != nil {
			return nil, err
		}
		if uid, err := peer(c); err == nil {
			for _, u := range p.uids {
				if u == uid {
					return c, nil
				}
			}
			log.Printf("WARNING: user %d tried to reach the core of AiSense", uid)
		}
		c.Close()
	}
}

func peer(c net.Conn) (uid uint32, err error) {
	raw, err := c.(*net.UnixConn).SyscallConn()
	if err != nil {
		return 0, err
	}
	var cred *syscall.Ucred
	if e := raw.Control(func(fd uintptr) {
		cred, err = syscall.GetsockoptUcred(int(fd), syscall.SOL_SOCKET, syscall.SO_PEERCRED)
	}); e != nil {
		return 0, e
	}
	if err != nil {
		return 0, err
	}
	return cred.Uid, nil
}

// Front is the part that faces the network.
type Front struct{ Socket string }

func (f Front) transport() *http.Transport {
	return &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "unix", f.Socket)
		},
		DisableCompression: true,
		DisableKeepAlives:  true, // a request must not fail on a connection from before a restart of the core
	}
}

// Info asks the core for the settings.
func (f Front) Info(ctx context.Context) (i FrontInfo, err error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	r, err := http.NewRequestWithContext(ctx, "GET", "http://core/front", nil)
	if err != nil {
		return i, err
	}
	a, err := f.transport().RoundTrip(r)
	if err != nil {
		return i, err
	}
	defer a.Body.Close()
	if a.StatusCode != http.StatusOK {
		return i, errors.New(a.Status)
	}
	return i, json.NewDecoder(a.Body).Decode(&i)
}

// Handler serves the page itself and hands the API on. Only what the API
// uses goes through; everything else a browser or an attacker sends stops here.
func (f Front) Handler() http.Handler {
	mux := http.NewServeMux()
	sub, _ := fs.Sub(static, "static")
	mux.Handle("GET /", http.FileServerFS(sub))
	languages := i18n.Script()
	mux.HandleFunc("GET /lang.js", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write(languages)
	})
	proxy := &httputil.ReverseProxy{
		Transport: f.transport(),
		Rewrite: func(p *httputil.ProxyRequest) {
			h := http.Header{clientHeader: {p.In.RemoteAddr}, "User-Agent": {""}}
			for _, k := range []string{"Content-Type", "X-Poll", "Origin", "Sec-Fetch-Site"} {
				if v := p.In.Header.Get(k); v != "" {
					h.Set(k, v)
				}
			}
			if c, err := p.In.Cookie(cookieName); err == nil {
				h.Set("Cookie", cookieName+"="+c.Value)
			}
			p.Out.Header = h
			p.Out.URL = &url.URL{Scheme: "http", Host: "core", Path: p.In.URL.Path, RawPath: p.In.URL.RawPath, RawQuery: p.In.URL.RawQuery}
			p.Out.Host = p.In.Host // compared with Origin
		},
		ModifyResponse: func(r *http.Response) error {
			for k := range r.Header {
				if k != "Content-Type" && k != "Content-Length" && k != "Set-Cookie" { // the rest is set here
					delete(r.Header, k)
				}
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			var big *http.MaxBytesError
			if errors.As(err, &big) {
				reply(w, nil, httpError{413, "the request is too large"})
				return
			}
			if r.Context().Err() == nil {
				trace.Errorf("the core of AiSense does not answer: %v", err)
			}
			w.Header().Set("X-Down", "1") // the page waits instead of taking clicks
			reply(w, nil, httpError{503, "AiSense is restarting, try again in a moment"})
		},
	}
	api := func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxBody(r.URL.Path))
		slow(w, r)
		proxy.ServeHTTP(w, r)
	}
	for _, m := range []string{"GET", "POST", "PUT", "DELETE"} {
		mux.HandleFunc(m+" /api/", api)
	}
	return secure(mux)
}

// slow gives the requests that install packages the time for it.
func slow(w http.ResponseWriter, r *http.Request) {
	if p := r.URL.Path; p == "/api/plugins/install" || p == "/api/wifi/install" || p == "/api/ssh/install" || p == "/api/updates/check" || strings.HasPrefix(p, "/api/packages/") {
		http.NewResponseController(w).SetWriteDeadline(time.Now().Add(30 * time.Minute))
	}
}

// Run serves until ctx ends or the core runs another program file, when systemd
// starts the new one. It waits for the core, and moves when the port changes.
func (f Front) Run(ctx context.Context, ready func(port int)) error {
	h := f.Handler()
	go f.blockPage(ctx)
	go f.portalPage(ctx)
	for told := false; ; {
		i, err := f.Info(ctx)
		if err == nil {
			told = false
			if err = f.serve(ctx, h, i, ready); err == errUpdated {
				log.Print("AiSense was updated, the admin page starts again")
				return nil
			} else if err != nil {
				return err
			}
		} else if !told && ctx.Err() == nil {
			trace.Warnf("waiting for the core of AiSense: %v", err)
			told = true
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(300 * time.Millisecond):
		}
	}
}

func (f Front) serve(ctx context.Context, h http.Handler, i FrontInfo, ready func(int)) error {
	cert, err := tls.X509KeyPair(i.Cert, i.Key)
	if err != nil {
		return fmt.Errorf("certificate: %w", err)
	}
	srv := &http.Server{
		Addr: ":" + strconv.Itoa(i.Port), Handler: h,
		TLSConfig:         &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12},
		ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 3 * time.Minute, IdleTimeout: 2 * time.Minute,
	}
	l, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return err
	}
	ready(i.Port)
	ended := make(chan error, 1)
	go func() { ended <- srv.ServeTLS(l, "", "") }()
	var result error
	for t := time.NewTicker(2 * time.Second); ; {
		select {
		case err := <-ended:
			return err
		case <-t.C:
			n, err := f.Info(ctx)
			if err != nil || n.equal(i) {
				continue // while the core restarts the page stays
			}
			if n.Program != i.Program {
				result = errUpdated
			}
		case <-ctx.Done():
		}
		t.Stop()
		sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(sctx)
		return result
	}
}
