package web

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os/exec"
	"os/user"
	"slices"
	"strings"
	"time"

	"aisense/internal/engine"
	"aisense/internal/nic"
	"aisense/internal/trace"
)

type card struct {
	Name    string     `json:"name"`
	System  string     `json:"system,omitempty"` // the machine's own name for it
	MAC     string     `json:"mac"`
	Driver  string     `json:"driver"`
	Cable   bool       `json:"cable"`
	Problem string     `json:"problem,omitempty"`
	WiFi    bool       `json:"wifi,omitempty"`
	Radio   *nic.Radio `json:"radio,omitempty"`
}

// cards lists the network cards of this machine, for assigning them.
func (s *Server) cards(*http.Request) (any, error) {
	l, err := s.Eng.Cards()
	if err != nil {
		return nil, err
	}
	out := []card{}
	for _, c := range l {
		out = append(out, card{c.Name, c.System, c.MAC, c.Driver, c.Carrier, c.Problem, c.WiFi, c.Radio()})
	}
	return out, nil
}

// module reads the SFP module of the card one interface sits on itself, or
// null. A VLAN or a bridge has none.
func (s *Server) module(r *http.Request) (any, error) {
	i := s.Eng.Draft().Iface(r.URL.Query().Get("interface"))
	if i == nil || i.MAC == "" {
		return nil, nil
	}
	if m, ok := nic.ReadModule(i.Device); ok {
		return m, nil
	}
	return nil, nil
}

func (s *Server) wifi(*http.Request) (any, error) {
	return map[string]bool{"ready": s.Eng.Hostapd()}, nil
}

// installWiFi adds the program that runs a Wi-Fi access point. The admin
// pressed a button that says so; it comes from the Ubuntu archive only.
func (s *Server) installWiFi(r *http.Request) (any, error) {
	if s.Eng.Hostapd() {
		return true, nil
	}
	return true, install(r, "hostapd", "iw")
}

// withDetail shows a plain message and keeps what the program said for a log.
type withDetail struct {
	error
	detail string
}

func (e *withDetail) Detail() string { return e.detail }
func (e *withDetail) Unwrap() error  { return e.error }

// install adds packages of Ubuntu.
func install(r *http.Request, pkgs ...string) error { return installFrom(r, true, 70, 300, pkgs...) }

// installFrom installs from the sources apt knows. With ubuntuOnly a package
// that is not Ubuntu's own is refused: its name alone decides what runs.
func installFrom(r *http.Request, ubuntuOnly bool, download, unpack int, pkgs ...string) error {
	if !online(r.Context()) {
		return errors.New("there is no Internet connection, so the packages cannot be downloaded. Nothing was changed. Check the WAN connection, then try again")
	}
	// systemd ends a step that takes longer, so nothing goes on after an error
	// was shown. Unpacking gets plenty: a package cut off half way stays half
	// configured, and a service that fails to start alone can take a minute. The
	// requests that install are given the time, see slow.
	apt := func(seconds int, args ...string) error {
		return aptRun(time.Duration(seconds+5)*time.Second, "", "systemd-run", append([]string{"--quiet", "--wait", "--collect", "--pipe", "--setenv=DEBIAN_FRONTEND=noninteractive", "--setenv=NEEDRESTART_SUSPEND=1",
			fmt.Sprintf("--property=RuntimeMaxSec=%d", seconds), "apt-get", "-q", "-o", "Acquire::Retries=1", "-o", "Acquire::http::Timeout=15", "-o", "DPkg::Lock::Timeout=300"}, args...)...)
	}
	failed := errors.New("the packages could not be downloaded, check the Internet connection. Nothing was changed")
	// Ends well even when nothing could be fetched, and badly for a fault in an
	// archive that is not needed here, so only the download tells. But when it
	// takes all its time, the connection stands still.
	start := time.Now()
	if err := apt(30, "update"); err != nil {
		trace.Warnf("updating the package list: %v", err)
		if time.Since(start) >= 30*time.Second {
			return failed
		}
	}
	// Everything is here before anything is installed: a connection that breaks
	// leaves the system as it was.
	if err := apt(download, append([]string{"install", "-y", "--no-install-recommends", "--download-only"}, pkgs...)...); err != nil {
		trace.Errorf("downloading %s: %v", strings.Join(pkgs, " and "), err)
		// The network is the usual reason, a broken source or package another.
		return &withDetail{failed, err.Error()}
	}
	for _, p := range pkgs {
		if ubuntuOnly && !fromUbuntu(p) {
			return fmt.Errorf("package %s is not in the Ubuntu archive; nothing was changed", p)
		}
	}
	if err := apt(unpack, append([]string{"install", "-y", "--no-install-recommends", "--no-download"}, pkgs...)...); err != nil {
		return err
	}
	log.Printf("packages %s installed by %s", strings.Join(pkgs, " and "), from(r))
	// The log rotation file of frr names the user of rsyslog. Without that user
	// logrotate ends with an error every day.
	if slices.Contains(pkgs, "frr") && !hasUser("syslog") {
		if err := aptRun(30*time.Second, "", "systemd-run", "--quiet", "--wait", "--collect", "useradd", "--system", "--no-create-home", "--shell", "/usr/sbin/nologin", "syslog"); err != nil {
			trace.Warnf("adding the user syslog for the log rotation of frr: %v", err)
		}
	}
	return nil
}

// Tests replace these.
var (
	hasUser = func(name string) bool {
		_, err := user.Lookup(name)
		return err == nil
	}
	aptRun     = engine.ExecFor
	fromUbuntu = func(p string) bool {
		b, _ := exec.Command("apt-cache", "show", p).Output()
		return strings.Contains(string(b), "Origin: Ubuntu")
	}
	// online connects to the Ubuntu archive, which says within seconds what apt
	// takes long to find out. A name alone may come from a DNS server nearby.
	online = func(ctx context.Context) bool {
		ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
		defer cancel()
		c, err := (&net.Dialer{}).DialContext(ctx, "tcp", "archive.ubuntu.com:80")
		if err != nil {
			return false
		}
		c.Close()
		return true
	}
)
