// Package web serves the admin UI over HTTPS and its JSON API, see front.go.
package web

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"embed"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"math/big"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"aisense/internal/activity"
	"aisense/internal/ai"
	"aisense/internal/announce"
	"aisense/internal/config"
	"aisense/internal/cron"
	"aisense/internal/ddns"
	"aisense/internal/diag"
	"aisense/internal/engine"
	"aisense/internal/gateway"
	"aisense/internal/guard"
	"aisense/internal/guests"
	"aisense/internal/i18n"
	"aisense/internal/letsencrypt"
	"aisense/internal/linktime"
	"aisense/internal/metrics"
	"aisense/internal/netlog"
	"aisense/internal/notify"
	"aisense/internal/plugin"
	"aisense/internal/rescue"
	"aisense/internal/selfupdate"
	"aisense/internal/sshd"
	"aisense/internal/sysinfo"
	"aisense/internal/trace"
	"aisense/internal/update"
	"aisense/internal/usage"
	"aisense/internal/users"
)

//go:embed static
var static embed.FS

// build identifies the embedded page. A tab still running an older one
// reloads itself when it sees this change.
var build = func() string {
	h := sha256.New()
	fs.WalkDir(static, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := static.ReadFile(p)
		h.Write(b)
		return err
	})
	h.Write(i18n.Script())
	return hex.EncodeToString(h.Sum(nil)[:8])
}()

type Server struct {
	recent        recentTraffic
	portalHashing sync.Mutex // one guest password check at a time
	Eng           *engine.Engine
	Logs          *netlog.Store
	AI            *ai.Assistant
	Releases      *update.Checker     // may be nil
	Updater       *selfupdate.Updater // may be nil
	Watch         bool                // look at the machine itself; off in tests

	machineMu   sync.Mutex
	machine     []string // what was wrong with it at the last look
	machineAt   time.Time
	sick        []string // drives that show signs of failing
	looking     bool     // a look is under way
	SeenFile    string   // when the events behind the bell were last looked at
	Offbox      *Offbox
	Plugins     *plugin.Manager
	Users       *users.Store
	LeaseFile   string
	Usage       *usage.Store // the traffic of every device
	Activity    *activity.Store
	Announced   *announce.Store
	LetsEncrypt *letsencrypt.Manager
	LinkTimes   *linktime.Tracker
	Guard       *guard.Monitor
	Logins      *guard.Logins
	Gateways    *gateway.Monitor
	DDNS        *ddns.Updater
	Metrics     *metrics.Store
	Cron        *cron.Runner
	Reporter    *notify.Reporter
	Guests      *guests.Store
	newsMu      sync.Mutex
	news        []notify.Event // about new devices, still to be sent
	ups         upsState
	pair        pairState
	PeerPort    int // of the other machine of a pair; 0 is the usual one
	SitePort    int // for tests; 0 is config.SitePort
	site        sitePair
	watch       diag.Watch     // speeds of the connections
	keys        []sshd.Account // SSH keys found in the home directories
	keysAt      time.Time
	TLSDir      string        // of the certificate of the page
	DDNSNow     chan<- string // asks for one name to be updated now
	Packages    *rescue.Packages
	auth        *auth
	routes      []string // every pattern that needs a session
}

type httpError struct {
	code int
	msg  string
}

func (e httpError) Error() string { return e.msg }

var errViewOnly = httpError{403, "your account can only view, not change anything"}

type handler func(r *http.Request) (any, error)

// Handler is the API. It runs in the core.
func (s *Server) Handler() http.Handler {
	s.auth = newAuth()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/login", s.login)
	mux.HandleFunc("GET /api/portal/preview", s.portalPreview)
	mux.HandleFunc("POST /api/logout", func(w http.ResponseWriter, r *http.Request) { s.auth.logout(r); reply(w, true, nil) })
	api := func(pattern string, h handler) {
		s.routes = append(s.routes, pattern)
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			me, ok := s.auth.valid(r, r.Header.Get("X-Poll") == "", s.live().Web.Roam)
			if !ok {
				reply(w, nil, httpError{401, "your session has expired"})
				return
			}
			if !me.Admin && r.Method != "GET" && pattern != "POST /api/password" {
				reply(w, nil, errViewOnly)
				return
			}
			r = r.WithContext(context.WithValue(r.Context(), identityKey{}, me))
			r.Body = http.MaxBytesReader(w, r.Body, maxBody(pattern))
			start := time.Now()
			v, err := h(r)
			// Only the path: requests may hold passwords.
			if err != nil {
				trace.Detail("%s %s from %s refused: %v", r.Method, r.URL.Path, from(r), err)
			} else if took := time.Since(start); r.Method != "GET" || took > 3*time.Second {
				trace.Detail("%s %s from %s done in %.2f s", r.Method, r.URL.Path, from(r), took.Seconds())
			}
			reply(w, v, err)
		})
	}
	do := func(f func() error) handler { return func(*http.Request) (any, error) { return true, f() } }
	api("GET /api/state", s.state)
	api("GET /api/protection", s.protection)
	api("POST /api/bans", s.ban)
	api("DELETE /api/bans/{ip}", s.unban)
	api("POST /api/quarantine", s.quarantine)
	api("DELETE /api/quarantine/{mac}", s.letOut)
	api("PUT /api/config", s.putConfig)
	// Changes to the running firewall are written to the journal.
	logged := func(what string, f func() error) handler {
		return func(r *http.Request) (any, error) {
			err := f()
			if err != nil {
				trace.Errorf("%s failed (from %s): %v", what, from(r), err)
			} else {
				log.Printf("%s (from %s)", what, from(r))
			}
			return true, err
		}
	}
	api("POST /api/apply", logged("applying the configuration on trial", s.Eng.Apply))
	api("POST /api/confirm", logged("keeping the configuration", s.Eng.Confirm))
	api("POST /api/extend", logged("giving the trial more time", s.Eng.Extend))
	api("POST /api/rollback", logged("restoring the previous configuration", s.Eng.Rollback))
	api("POST /api/discard", do(s.Eng.Discard))
	api("POST /api/audit", func(*http.Request) (any, error) { return s.Eng.Audit(), nil })
	api("GET /api/logs", s.logs)
	api("GET /api/logs/size", s.logSizes)
	api("GET /api/cards", s.cards)
	api("GET /api/module", s.module)
	api("GET /api/wifi", s.wifi)
	api("POST /api/wifi/install", s.installWiFi)
	api("POST /api/diag/{tool}", s.diagTool)
	api("POST /api/capture", s.capture)
	api("POST /api/power", s.power)
	api("POST /api/wake", s.wake)
	api("GET /api/ddns", func(*http.Request) (any, error) {
		if s.DDNS == nil {
			return []ddns.Status{}, nil
		}
		return s.DDNS.Status(), nil
	})
	api("POST /api/ddns/{id}", func(r *http.Request) (any, error) {
		select {
		case s.DDNSNow <- r.PathValue("id"):
		default:
		}
		return true, nil
	})
	api("GET /api/neighbors", s.neighbors)
	api("GET /api/routes", func(r *http.Request) (any, error) { return diag.Routes(r.Context()) })
	api("GET /api/states", func(r *http.Request) (any, error) { return diag.Connections(r.URL.Query().Get("ip"), 500) })
	full := func(pattern string, h handler) {
		api(pattern, func(r *http.Request) (any, error) {
			if !who(r).Admin {
				return nil, errViewOnly
			}
			return h(r)
		})
	}
	s.activityRoutes(full)
	full("POST /api/self-update", s.selfUpdate)
	full("POST /api/alerts/seen", s.seeAlerts)
	full("POST /api/ubuntu-update", s.updateUbuntu)
	full("POST /api/updates/check", checkUpdates)
	api("GET /api/ubuntu-update", s.ubuntuState)
	full("GET /api/ubuntu-update/log", func(*http.Request) (any, error) {
		b, err := os.ReadFile(ubuntuLog)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		return update.WithChecks(string(b), update.Notes(ubuntuCheckLog)), nil
	})
	full("GET /api/self-update/log", func(*http.Request) (any, error) {
		installs, checks := "", ""
		if s.Updater != nil {
			installs = s.Updater.Log()
		}
		if s.Releases != nil {
			checks = update.Notes(s.Releases.LogFile)
		}
		return update.WithChecks(installs, checks), nil
	})
	full("GET /api/sockets", func(r *http.Request) (any, error) { return diag.Sockets(r.Context()) })
	full("GET /api/running-rules", func(r *http.Request) (any, error) { return diag.Ruleset(r.Context()) })
	full("GET /api/processes", func(*http.Request) (any, error) { return diag.Processes(), nil })
	api("GET /api/metrics", func(r *http.Request) (any, error) {
		hours, _ := strconv.Atoi(r.URL.Query().Get("hours"))
		if s.Metrics == nil {
			return metrics.Report{Samples: []metrics.Sample{}}, nil
		}
		return s.Metrics.Since(time.Now(), time.Duration(min(max(hours, 1), 24*366))*time.Hour, 360), nil
	})
	api("GET /api/traffic", s.traffic)
	api("GET /api/devices", s.devices)
	api("GET /api/activity", s.activityView)
	api("GET /api/usage", s.usageView)
	api("DELETE /api/usage", func(*http.Request) (any, error) {
		s.Usage.Clear()
		return true, nil
	})
	api("GET /api/packages", s.packages)
	api("POST /api/packages/{service}", s.installService)
	api("GET /api/upnp", s.upnpState)
	api("GET /api/openvpn", s.openvpnState)
	api("GET /api/ipsec", s.ipsecState)
	api("GET /api/ipsec/client", s.ipsecClient)
	full("GET /api/openvpn/users/{id}", s.openvpnProfile)
	full("POST /api/logs/clear", s.clearLogs)
	full("GET /api/smart", func(r *http.Request) (any, error) {
		if _, err := lookProgram("smartctl"); err != nil {
			return map[string]any{"installed": false, "disks": diag.Disks()}, nil
		}
		return map[string]any{"installed": true, "disks": diag.Smart(r.Context())}, nil
	})
	api("POST /api/smart/{disk}/test", func(r *http.Request) (any, error) {
		return true, diag.SelfTest(r.Context(), r.PathValue("disk"))
	})
	api("GET /api/notify", s.notifyState)
	api("POST /api/notify/test/{channel}", s.testNotify)
	api("GET /api/igmp", s.igmpState)
	api("GET /api/ups", s.upsView)
	s.letsencryptRoutes(api)
	full("GET /api/cron", func(*http.Request) (any, error) {
		if s.Cron == nil {
			return map[string]cron.Run{}, nil
		}
		return s.Cron.Runs(), nil
	})
	api("POST /api/cron/{id}/run", func(r *http.Request) (any, error) {
		for _, j := range s.live().Cron {
			if j.ID == r.PathValue("id") && s.Cron != nil {
				if !s.Cron.Start(context.Background(), j) {
					return nil, errors.New("this task is still running")
				}
				return true, nil
			}
		}
		return nil, errors.New("apply the task first, then run it")
	})
	api("POST /api/upnp/clear", func(*http.Request) (any, error) { return true, s.Eng.ClearUPnP() })
	api("GET /api/certificate", s.certificate)
	api("POST /api/certificate", s.setCertificate)
	api("GET /api/updates", updates)
	api("POST /api/release", func(r *http.Request) (any, error) { // ask now
		if s.Releases == nil {
			return update.View{}, nil
		}
		live, _ := s.Eng.Live()
		return s.Releases.Check(r.Context(), live.ReleaseSource()), nil
	})
	api("GET /api/self-update", func(*http.Request) (any, error) {
		if s.Updater == nil {
			return selfupdate.State{}, nil
		}
		return s.Updater.State(), nil
	})
	api("POST /api/defaults", func(r *http.Request) (any, error) {
		log.Printf("rules and services put back to the defaults in the draft (from %s)", from(r))
		return true, s.Eng.Defaults()
	})
	api("GET /api/leases", s.leases)
	api("GET /api/guests", s.guestList)
	api("POST /api/guests/{mac}", s.guestSet)
	api("GET /api/journal/{source}", s.journal)
	api("GET /api/interfaces", func(*http.Request) (any, error) { c, _ := s.Eng.Live(); return sysinfo.Details(c), nil })
	api("GET /api/internet", func(r *http.Request) (any, error) {
		c, _ := s.Eng.Live()
		return sysinfo.Internet(r.Context(), c), nil
	})
	api("GET /api/dns/encryptable", func(r *http.Request) (any, error) {
		c, _ := s.Eng.Live()
		return sysinfo.Encryptable(r.Context(), c), nil
	})
	api("POST /api/interfaces/{id}/renew", s.renew)
	api("GET /api/gateways", func(*http.Request) (any, error) { return s.gateways(), nil })
	api("GET /api/services", s.listServices)
	api("POST /api/services/{id}/restart", s.restartService)
	api("POST /api/services/{id}/{verb}", s.switchService)
	api("GET /api/auto-rules", s.autoRules)
	api("GET /api/ruleset", func(*http.Request) (any, error) { _, rs := s.Eng.Live(); return rs, nil })
	api("GET /api/history", func(*http.Request) (any, error) {
		return map[string]any{"copies": s.Eng.Copies(), "next": s.Eng.NextBackup()}, nil
	})
	api("POST /api/history", func(*http.Request) (any, error) { return s.Eng.Backup() })
	api("POST /api/history/{name}", func(r *http.Request) (any, error) { return true, s.Eng.LoadHistory(r.PathValue("name")) })
	api("POST /api/password", s.password)
	api("POST /api/backup", s.backup)
	api("POST /api/restore", s.restore)
	api("POST /api/import/pfsense", s.importPfsense)
	api("GET /api/offbox", s.offboxStatus)
	api("GET /api/offbox/files", s.offboxFiles)
	api("POST /api/offbox/send", s.offboxSend)
	api("POST /api/offbox/restore", s.offboxRestore)
	api("GET /api/ai", func(r *http.Request) (any, error) {
		return struct {
			ai.View
			Agreed bool `json:"agreed"`
		}{s.AI.View(), s.aiAgreed(who(r).Name)}, nil
	})
	if s.AI != nil {
		s.AI.Facts = s.assistantFacts
	}
	api("POST /api/ai/allow", func(r *http.Request) (any, error) {
		var in struct {
			ID  string
			Yes bool
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			return nil, err
		}
		if in.Yes {
			log.Printf("assistant allowed to look up private data from %s", from(r))
		}
		return true, s.AI.Answer(in.ID, in.Yes)
	})
	api("POST /api/ai/agree", func(r *http.Request) (any, error) { return true, s.aiAgree(who(r).Name, true) })
	api("POST /api/ai/key", func(r *http.Request) (any, error) {
		var in struct {
			Provider, Key string
			Remove        bool
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			return nil, err
		}
		var err error
		if in.Remove {
			err = s.AI.Forget(in.Provider)
		} else {
			err = s.AI.Configure(in.Provider, in.Key)
		}
		if err != nil {
			return nil, err
		}
		log.Printf("assistant provider or API key changed from %s", from(r))
		return true, nil
	})
	api("GET /api/ai/models", func(*http.Request) (any, error) { return s.AI.Models() })
	api("POST /api/ai/model", func(r *http.Request) (any, error) {
		var in struct{ Model string }
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			return nil, err
		}
		return true, s.AI.SetModel(in.Model)
	})
	api("POST /api/ai/reset", do(s.AI.Reset))
	api("POST /api/ai/chat", func(r *http.Request) (any, error) {
		var in struct{ Text string }
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			return nil, err
		}
		if !s.aiAgreed(who(r).Name) {
			return nil, errors.New("read what is sent to the AI company and agree first")
		}
		return true, s.AI.Send(in.Text)
	})
	api("DELETE /api/ai/proposals/{id}", func(r *http.Request) (any, error) { return true, s.AI.Delete(r.PathValue("id")) })
	api("POST /api/ai/proposals/{id}/{verb}", func(r *http.Request) (any, error) {
		v := r.PathValue("verb")
		if v != "approve" && v != "reject" {
			return nil, httpError{404, "no such action"}
		}
		var in struct{ Secrets []map[string]string }
		if r.ContentLength > 0 {
			if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
				return nil, err
			}
		}
		return true, s.AI.Decide(r.PathValue("id"), v == "approve", in.Secrets...)
	})
	s.pluginRoutes(api)
	s.userRoutes(api)
	s.portalRoutes(api)
	s.pppoeRoutes(api)
	api("GET /api/ha", s.haState)
	api("POST /api/ha/maintenance", s.haMaintenance)
	api("POST /api/ha/resolve", s.haResolve)
	s.siteRoutes(api)
	s.sshRoutes(api)
	api("GET /api/disk", s.diskUsage)
	full("POST /api/disk/clean", s.cleanPackages)
	s.blocklistRoutes(api)
	api("GET /api/shaper", func(*http.Request) (any, error) { return s.Eng.ShapeStatus(), nil })
	api("GET /api/time", func(r *http.Request) (any, error) { return s.Eng.TimeStatus(r.Context()), nil })
	api("GET /api/vpn", s.vpnStatus)
	api("POST /api/vpn/{id}/config", s.vpnClient)
	api("POST /api/vpn/sites/{id}/config", s.vpnSite)
	return secure(http.NewCrossOriginProtection().Handler(mux))
}

func secure(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d := w.Header()
		policy := "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'"
		// The preview shows a page the admin wrote, as a picture: it gets an origin
		// of its own and can neither run nor send anything. Set here, where the
		// front sets its headers: it passes none of the core's on.
		if r.URL.Path == "/api/portal/preview" {
			policy = portalPolicy + "; frame-ancestors 'none'; base-uri 'none'; sandbox"
		}
		d.Set("Content-Security-Policy", policy)
		d.Set("X-Content-Type-Options", "nosniff")
		d.Set("Referrer-Policy", "no-referrer")
		d.Set("Cache-Control", "no-store")
		d.Set("X-UI", build)
		h.ServeHTTP(w, r)
	})
}

func reply(w http.ResponseWriter, v any, err error) {
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		code := 400
		var he httpError
		if errors.As(err, &he) {
			code = he.code
		} else if errors.Is(err, engine.ErrConflict) || errors.Is(err, engine.ErrPending) {
			code = 409
		}
		w.WriteHeader(code)
		v = map[string]string{"error": err.Error()}
	}
	json.NewEncoder(w).Encode(v)
}

func (s *Server) live() *config.Config { c, _ := s.Eng.Live(); return c }

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r)
	who := s.sender(ip)
	var in struct{ User, Password string }
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in); err != nil {
		reply(w, nil, errors.New("invalid request"))
		return
	}
	s.auth.hashing.Lock()
	defer s.auth.hashing.Unlock()
	if t := s.Eng.SignInBlocked(ip); !t.IsZero() {
		reply(w, nil, httpError{429, fmt.Sprintf("this machine tried too many wrong passwords and may sign in again in %d minutes", int(time.Until(t).Minutes())+1)})
		return
	}
	// Also holds when the firewall rules cannot be changed.
	limit, live := maxFails, s.live()
	if !live.Protect.Disabled {
		limit = live.Protect.WithDefaults().AdminTries
	}
	if s.auth.locked(who, limit) {
		reply(w, nil, httpError{429, "too many wrong attempts, try again in 5 minutes"})
		return
	}
	me, ok := s.identify(in.User, in.Password)
	if !ok {
		s.auth.fail(who)
		if s.Logins != nil {
			s.Logins.Fail(ip, "admin page", time.Now())
		}
		trace.Warnf("failed login from %s", ip)
		reply(w, nil, httpError{401, "wrong user name or password"})
		return
	}
	s.auth.login(w, who, ip, me)
	if s.Logins != nil {
		s.Logins.OK(ip)
	}
	log.Printf("%s logged in from %s", me.Name, ip)
	reply(w, true, nil)
}

// sender names who is behind an address, for counting wrong passwords.
func (s *Server) sender(ip string) string {
	a, err := netip.ParseAddr(strings.TrimSuffix(ip, "/64"))
	if err != nil {
		return ip
	}
	return s.Eng.Who(a).String()
}

func (s *Server) state(r *http.Request) (any, error) {
	live, _ := s.Eng.Live()
	links, asks := s.Plugins.Links()
	snap := s.Eng.Snapshot()
	snap.Warnings = append(append(snap.Warnings, s.Packages.Warnings()...), sysinfo.Exposure()...)
	snap.Warnings = append(snap.Warnings, s.missingWarnings()...)
	status := sysinfo.Read(live)
	snap.Warnings = append(snap.Warnings, s.trouble(status)...)
	return struct {
		Recent [][3]int64 `json:"recent"`
		engine.Snapshot
		Alerts  []alert        `json:"alerts"`
		Status  sysinfo.Status `json:"status"`
		LogErr  string         `json:"log_error"`
		Links   []plugin.Link  `json:"plugin_pages"`
		Asks    int            `json:"plugin_asks"`
		User    identity       `json:"user"`
		Guard   string         `json:"protection"`
		WANs    []gateway.WAN  `json:"wans"`
		Version string         `json:"aisense_version"`
		Release update.View    `json:"release"`
		// Since when each interface has had its network, or has not.
		LinkTimes map[string]linktime.View `json:"link_times"`
	}{s.recent.get(), snap, s.alerts(snap.Audit.Incidents, status, time.Now()), status, s.Logs.Err(), links, asks, who(r), s.protectionState(), s.gateways().WANs, s.Plugins.Version, s.release(), s.linkTimes()}, nil
}

func (s *Server) linkTimes() map[string]linktime.View {
	if s.LinkTimes == nil {
		return map[string]linktime.View{}
	}
	return s.LinkTimes.View(time.Now())
}

func (s *Server) release() update.View {
	if s.Releases == nil {
		return update.View{}
	}
	return s.Releases.View()
}

// selfUpdate installs the newest release, which the admin has confirmed.
func (s *Server) selfUpdate(r *http.Request) (any, error) {
	if s.Updater == nil || s.Releases == nil {
		return nil, errors.New("this installation cannot update itself: run install.sh of the new version once")
	}
	v := s.release()
	log.Printf("update to AiSense %s started from %s", v.Version, from(r))
	var in struct {
		PPPoE bool `json:"pppoe"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	return true, s.Updater.Install(v.Release, in.PPPoE)
}

// trouble is what is going wrong now and will be noticed by the users soon.
func (s *Server) trouble(st sysinfo.Status) (out []string) {
	if s.Watch {
		out = append(out, s.machineTrouble()...)
		out = append(out, s.strangeKeys()...)
	}
	if s.Eng != nil {
		out = append(out, s.Eng.DNSTrouble()...)
	}
	if st.MemTotal > 0 && st.MemUsed*100 >= st.MemTotal*95 {
		out = append(out, "The memory is almost full. Programs may be stopped: turn off a service that needs much memory.")
	}
	if st.Machine.Temp >= 85 {
		out = append(out, "The processor is very hot. Check the fan, and give the machine air.")
	}
	if st.StatesMax > 0 && st.States*5 >= st.StatesMax*4 {
		out = append(out, fmt.Sprintf("The table of open connections is %d%% full. When it is full, new connections fail. A machine may be infected, or under attack: see Status, System Logs.", st.States*100/st.StatesMax))
	}
	if s.Eng != nil {
		live, _ := s.Eng.Live()
		out = append(out, clashes(live, st)...)
	}
	if s.Gateways != nil {
		for _, name := range s.Gateways.Unstable() {
			out = append(out, fmt.Sprintf("%s keeps failing and coming back. Check its cable and modem, or ask the provider.", name))
		}
	}
	return out
}

// gateways is the state of every WAN.
func (s *Server) gateways() gateway.View {
	if s.Gateways == nil { // tests
		return gateway.View{WANs: []gateway.WAN{}}
	}
	v := s.Gateways.View()
	// A PPPoE line has its route on the device, with no gateway in it: show
	// the address of the provider's end instead of the device's name.
	c, _ := s.Eng.Live()
	peers := map[string]string{}
	for _, d := range sysinfo.Details(c) {
		peers[d.ID] = d.Gateway
	}
	v.WANs = slices.Clone(v.WANs)
	for i, w := range v.WANs {
		if n := c.Iface(w.ID); n != nil && n.Mode == "pppoe" && w.V4.Gateway == n.L3() && peers[w.ID] != "" {
			v.WANs[i].V4.Gateway = peers[w.ID]
		}
	}
	return v
}

func (s *Server) putConfig(r *http.Request) (any, error) {
	rev, err := strconv.Atoi(r.URL.Query().Get("rev"))
	if err != nil || rev < 0 {
		return nil, errors.New("rev is missing")
	}
	b, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	c, err := config.Parse(b)
	if err != nil {
		return nil, err
	}
	if err := allowsMe(c, clientIP(r)); err != nil {
		return nil, err
	}
	return true, s.Eng.SetDraft(c, rev)
}

func allowsMe(c *config.Config, me string) error {
	a, err := netip.ParseAddr(me)
	if len(c.Web.Allow) == 0 || err != nil || a.Unmap().IsLoopback() {
		return nil
	}
	for _, x := range c.Web.Allow {
		if p, err := config.ParseAddress(x); err == nil && p.Contains(a.Unmap().WithZone("")) {
			return nil
		}
	}
	return fmt.Errorf("your own address %s is not among those that may administer: add it, or you would be shut out", me)
}

func (s *Server) logs(r *http.Request) (any, error) {
	q := r.URL.Query()
	port, _ := strconv.Atoi(q.Get("port"))
	mins, _ := strconv.Atoi(q.Get("minutes"))
	if mins < 1 {
		mins = 60
	}
	since := time.Now().Add(-time.Duration(mins) * time.Minute)
	c, _ := s.Eng.Live()
	e, total := s.Logs.Query(netlog.Filter{Action: q.Get("action"), Src: q.Get("src"), Dst: q.Get("dst"), DstPort: port, Since: since, Limit: c.Logs.ShownLines()})
	if c.Logs.OldestFirst {
		slices.Reverse(e)
	}
	// The country of the address that is not ours.
	l := []located{}
	for _, x := range e {
		cc := s.Eng.Geo.Country(x.Src)
		if cc == "" {
			cc = s.Eng.Geo.Country(x.Dst)
		}
		l = append(l, located{x, cc})
	}
	return map[string]any{"entries": l, "total": total, "summary": s.Logs.Summarize(since)}, nil
}

// Certificate reads the TLS pair from dir, creating a self-signed one once.
func Certificate(dir, host string) (cert, private []byte, err error) {
	certMu.Lock()
	defer certMu.Unlock()
	crt, key := filepath.Join(dir, "server.crt"), filepath.Join(dir, "server.key")
	if _, err := tls.LoadX509KeyPair(crt, key); err != nil { // none yet, or damaged
		k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			return nil, nil, err
		}
		sn, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
		t := &x509.Certificate{SerialNumber: sn, Subject: pkix.Name{CommonName: host, Organization: []string{"AiSense"}},
			DNSNames: []string{host}, NotBefore: time.Now().Add(-24 * time.Hour), NotAfter: time.Now().AddDate(10, 0, 0),
			KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, BasicConstraintsValid: true}
		der, err := x509.CreateCertificate(rand.Reader, t, t, &k.PublicKey, k)
		if err != nil {
			return nil, nil, err
		}
		kb, err := x509.MarshalPKCS8PrivateKey(k)
		if err != nil {
			return nil, nil, err
		}
		if err := engine.WriteFile(key, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: kb}), 0o600); err != nil {
			return nil, nil, err
		}
		if err := engine.WriteFile(crt, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o644); err != nil {
			return nil, nil, err
		}
	}
	if cert, err = os.ReadFile(crt); err != nil {
		return nil, nil, err
	}
	private, err = os.ReadFile(key)
	return cert, private, err
}
