package web

import (
	"aisense/internal/trace"
	"aisense/internal/update"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"aisense/internal/engine"
)

type certInfo struct {
	Subject string    `json:"subject"`
	Issuer  string    `json:"issuer"`
	Names   []string  `json:"names"`
	Expires time.Time `json:"expires"`
	Own     bool      `json:"own"` // made by AiSense itself
}

func (s *Server) certificate(*http.Request) (any, error) {
	pair, err := tls.LoadX509KeyPair(filepath.Join(s.TLSDir, "server.crt"), filepath.Join(s.TLSDir, "server.key"))
	if err != nil {
		return nil, errors.New("the certificate cannot be read")
	}
	c, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil {
		return nil, err
	}
	names := append([]string{}, c.DNSNames...)
	for _, ip := range c.IPAddresses {
		names = append(names, ip.String())
	}
	return certInfo{c.Subject.CommonName, c.Issuer.CommonName, names, c.NotAfter, len(c.Issuer.Organization) == 1 && c.Issuer.Organization[0] == "AiSense"}, nil
}

// checkCertificate refuses a pair the page could not be served with.
func checkCertificate(cert, key []byte, now time.Time) error {
	pair, err := tls.X509KeyPair(cert, key)
	if err != nil {
		return errors.New("the certificate and the key do not belong together, or are not PEM text without a password")
	}
	c, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil {
		return errors.New("the certificate cannot be read")
	}
	if now.After(c.NotAfter) || now.Before(c.NotBefore) {
		return errors.New("the certificate is not valid today")
	}
	return nil
}

// setCertificate takes a certificate of the admin, or with nothing given makes
// a new one of AiSense's own. The page restarts with it by itself.
func (s *Server) setCertificate(r *http.Request) (any, error) {
	var in struct{ Cert, Key string }
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&in); err != nil {
		return nil, err
	}
	if s.live().ACME.Enabled {
		return nil, errors.New("Let's Encrypt looks after the certificate: turn it off first")
	}
	crt, key := filepath.Join(s.TLSDir, "server.crt"), filepath.Join(s.TLSDir, "server.key")
	if in.Cert == "" && in.Key == "" {
		if err := errors.Join(os.Remove(crt), os.Remove(key)); err != nil {
			return nil, err
		}
		_, _, err := Certificate(s.TLSDir, s.live().Hostname)
		log.Printf("a new web certificate was made (from %s)", from(r))
		return true, err
	}
	if err := checkCertificate([]byte(in.Cert), []byte(in.Key), time.Now()); err != nil {
		return nil, err
	}
	if err := errors.Join(engine.WriteFile(key, []byte(in.Key), 0o600), engine.WriteFile(crt, []byte(in.Cert), 0o644)); err != nil {
		return nil, err
	}
	log.Printf("another web certificate was installed (from %s)", from(r))
	return true, nil
}

type aptUpdate struct {
	Name string `json:"name"`
	Old  string `json:"old"`
	New  string `json:"new"`
}

// parseUpdates reads "Inst name [old] (new ..." lines of a simulated upgrade.
func parseUpdates(out string) []aptUpdate {
	l := []aptUpdate{}
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) < 3 || f[0] != "Inst" {
			continue
		}
		u := aptUpdate{Name: f[1]}
		rest := f[2:]
		if strings.HasPrefix(rest[0], "[") {
			u.Old, rest = strings.Trim(rest[0], "[]"), rest[1:]
		}
		if len(rest) > 0 {
			u.New = strings.Trim(rest[0], "()")
		}
		l = append(l, u)
	}
	return l
}

// updates lists what Ubuntu has newer, as of the last time it looked. It only
// simulates: nothing is changed.
// checkUpdates fetches the package lists of today, then answers as updates.
func checkUpdates(r *http.Request) (any, error) {
	if ubuntuRunning(r.Context()) {
		return nil, errors.New("Ubuntu is being updated already")
	}
	if !online(r.Context()) {
		update.Note(ubuntuCheckLog, "could not be checked: there is no Internet connection")
		return nil, errors.New("there is no Internet connection, so it cannot be checked. Check the WAN connection, then try again")
	}
	// Ends well also when a source cannot be fetched; a standing connection is
	// ended by the time limit.
	if err := aptRun(125*time.Second, "", "systemd-run", "--quiet", "--wait", "--collect", "--pipe", "--property=RuntimeMaxSec=120",
		"apt-get", "-q", "-o", "Acquire::Retries=1", "-o", "Acquire::http::Timeout=15", "update"); err != nil {
		trace.Warnf("updating the package list: %v", err)
		update.Note(ubuntuCheckLog, "apt-get update failed: %v", err)
		return nil, errors.New("apt could not be asked for updates, see the AiSense log")
	}
	v, err := updates(r)
	if err != nil {
		update.Note(ubuntuCheckLog, "the packages could not be listed: %v", err)
		return nil, err
	}
	// apt-get update ends well even when a source cannot be fetched.
	switch l, _ := v.([]aptUpdate); len(l) {
	case 0:
		update.Note(ubuntuCheckLog, "checked: everything is up to date")
	default:
		update.Note(ubuntuCheckLog, "checked: %d packages can be updated", len(l))
	}
	return v, nil
}

func updates(r *http.Request) (any, error) {
	ctx, end := context.WithTimeout(r.Context(), time.Minute)
	defer end()
	cmd := exec.CommandContext(ctx, "apt-get", "-s", "-q", "-o", "Debug::NoLocking=1", "--with-new-pkgs", "upgrade")
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	b, err := cmd.Output()
	if err != nil {
		return nil, errors.New("apt could not be asked for updates, see the AiSense log")
	}
	return parseUpdates(string(b)), nil
}
