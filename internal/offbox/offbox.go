// Package offbox stores files elsewhere: over SFTP or WebDAV with what the
// system has, and through rclone for FTP, Windows shares and cloud services.
package offbox

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"aisense/internal/config"
)

const limit = 16 << 20 // no backup is larger

// Store is one destination.
type Store interface {
	List(context.Context) ([]string, error) // the names of the files in the folder
	Put(context.Context, string, []byte) error
	Get(context.Context, string) ([]byte, error)
	Delete(context.Context, string) error
}

// Open returns the destination of the settings. dir keeps the key for SFTP and
// what is known of the servers.
func Open(o config.Offbox, dir string) (Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	if o.Kind == "sftp" {
		if _, err := PublicKey(dir); err != nil {
			return nil, err
		}
		return &sftp{o, dir}, nil
	}
	if o.Kind == "webdav" {
		return newDAV(o, dir), nil
	}
	return &rclone{o, dir}, nil
}

// PublicKey is what the other machine must allow for SFTP. The key is made the
// first time.
func PublicKey(dir string) (string, error) {
	key := filepath.Join(dir, "key")
	if _, err := os.Stat(key + ".pub"); err != nil {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return "", err
		}
		os.Remove(key)
		if out, err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", "aisense-backup", "-f", key).CombinedOutput(); err != nil {
			return "", fmt.Errorf("the key could not be made: %s", bytes.TrimSpace(out))
		}
	}
	b, err := os.ReadFile(key + ".pub")
	return strings.TrimSpace(string(b)), err
}

func readLimited(file string) ([]byte, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, limit))
}

type sftp struct {
	o   config.Offbox
	dir string
}

// run gives sftp one command. Arguments are checked by the settings and by
// quote, so none can start another.
func (s *sftp) run(ctx context.Context, command string) (string, error) {
	host, port := s.o.HostPort()
	if net.ParseIP(host) != nil && strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	c := exec.CommandContext(ctx, "sftp", "-q", "-b", "-", "-F", "none", "-i", filepath.Join(s.dir, "key"),
		"-o", "BatchMode=yes", "-o", "IdentitiesOnly=yes", "-o", "ConnectTimeout=15",
		// The server's key is remembered the first time and must stay the same.
		"-o", "StrictHostKeyChecking=accept-new", "-o", "UserKnownHostsFile="+filepath.Join(s.dir, "known_hosts"), "-o", "GlobalKnownHostsFile=/dev/null",
		"-P", strconv.Itoa(port), "--", s.o.User+"@"+host)
	c.Stdin = strings.NewReader(command + "\n")
	var out, errs bytes.Buffer
	c.Stdout, c.Stderr = &out, &errs
	if err := c.Run(); err != nil {
		why := strings.TrimSpace(errs.String())
		if why == "" {
			why = err.Error()
		}
		return "", errors.New(why[max(0, len(why)-300):])
	}
	return out.String(), nil
}

func quote(s string) string { return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"` }

func (s *sftp) folder() string {
	if s.o.Path == "" {
		return "."
	}
	return strings.TrimPrefix(s.o.Path, "~/")
}

func (s *sftp) remote(name string) string { return quote(path.Join(s.folder(), name)) }

func (s *sftp) List(ctx context.Context) ([]string, error) {
	out, err := s.run(ctx, "ls -1 "+quote(s.folder()))
	if err != nil {
		return nil, err
	}
	var l []string
	for _, line := range strings.Split(out, "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "sftp>") {
			l = append(l, path.Base(line))
		}
	}
	return l, nil
}

func (s *sftp) Put(ctx context.Context, name string, data []byte) error {
	tmp := filepath.Join(s.dir, "sending")
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	defer os.Remove(tmp)
	// Under another name first: a broken line leaves no half file that looks whole.
	_, err := s.run(ctx, "put "+quote(tmp)+" "+s.remote(name+".part")+"\nrename "+s.remote(name+".part")+" "+s.remote(name))
	return err
}

func (s *sftp) Get(ctx context.Context, name string) ([]byte, error) {
	tmp := filepath.Join(s.dir, "fetched")
	defer os.Remove(tmp)
	if _, err := s.run(ctx, "get "+s.remote(name)+" "+quote(tmp)); err != nil {
		return nil, err
	}
	return readLimited(tmp)
}

func (s *sftp) Delete(ctx context.Context, name string) error {
	_, err := s.run(ctx, "rm "+s.remote(name))
	return err
}

type dav struct {
	o    config.Offbox
	base string
	c    *http.Client
}

func newDAV(o config.Offbox, dir string) *dav {
	t := http.DefaultTransport.(*http.Transport).Clone()
	if o.OwnCert {
		u, _ := url.Parse(o.Address)
		pin := filepath.Join(dir, "cert-"+hex.EncodeToString(sum([]byte(u.Host)))[:16])
		t.TLSClientConfig = &tls.Config{InsecureSkipVerify: true, VerifyConnection: func(cs tls.ConnectionState) error {
			// A certificate that is valid by itself needs no memory.
			opts := x509.VerifyOptions{DNSName: cs.ServerName, Intermediates: x509.NewCertPool()}
			for _, c := range cs.PeerCertificates[1:] {
				opts.Intermediates.AddCert(c)
			}
			if _, err := cs.PeerCertificates[0].Verify(opts); err == nil {
				return nil
			}
			now := hex.EncodeToString(sum(cs.PeerCertificates[0].Raw))
			if b, err := os.ReadFile(pin); err == nil {
				if string(b) != now {
					return errors.New("the certificate of the server is not the one seen first; if you renewed it, turn the option off, save, and turn it on again")
				}
				return nil
			}
			return os.WriteFile(pin, []byte(now), 0o600)
		}}
	} else {
		// Turned off again: the next one is learned afresh.
		if u, err := url.Parse(o.Address); err == nil {
			os.Remove(filepath.Join(dir, "cert-"+hex.EncodeToString(sum([]byte(u.Host)))[:16]))
		}
	}
	return &dav{o, strings.TrimSuffix(o.Address, "/") + "/", &http.Client{Transport: t, Timeout: time.Minute,
		// The password goes nowhere else.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func sum(b []byte) []byte { h := sha256.Sum256(b); return h[:] }

func (d *dav) do(ctx context.Context, method, name string, body []byte, ok ...int) ([]byte, error) {
	r, err := http.NewRequestWithContext(ctx, method, d.base+url.PathEscape(name), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if d.o.User != "" {
		r.SetBasicAuth(d.o.User, d.o.Passwd)
	}
	if method == "PROPFIND" {
		r.Header.Set("Depth", "1")
	}
	res, err := d.c.Do(r)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, limit))
	if err != nil {
		return nil, err
	}
	if !slices.Contains(ok, res.StatusCode) {
		switch res.StatusCode {
		case 401, 403:
			return nil, errors.New("the server refuses the user name or password")
		case 404, 409:
			return nil, errors.New("the folder does not exist on the server")
		}
		return nil, fmt.Errorf("the server answered %s", res.Status)
	}
	return b, nil
}

func (d *dav) List(ctx context.Context) ([]string, error) {
	b, err := d.do(ctx, "PROPFIND", "", nil, 207)
	if err != nil {
		return nil, err
	}
	var m struct {
		Responses []struct {
			Href string `xml:"href"`
		} `xml:"response"`
	}
	if err := xml.Unmarshal(b, &m); err != nil {
		return nil, errors.New("the server does not answer as a WebDAV folder")
	}
	var l []string
	for _, r := range m.Responses {
		if u, err := url.Parse(r.Href); err == nil && !strings.HasSuffix(u.Path, "/") {
			l = append(l, path.Base(u.Path))
		}
	}
	return l, nil
}

func (d *dav) Put(ctx context.Context, name string, data []byte) error {
	_, err := d.do(ctx, "PUT", name, data, 200, 201, 204)
	return err
}

func (d *dav) Get(ctx context.Context, name string) ([]byte, error) {
	return d.do(ctx, "GET", name, nil, 200)
}

func (d *dav) Delete(ctx context.Context, name string) error {
	_, err := d.do(ctx, "DELETE", name, nil, 200, 204)
	return err
}
