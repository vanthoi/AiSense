// Package letsencrypt gets and renews the certificate of the admin page with
// ACME (RFC 8555), proving the name with a DNS record.
package letsencrypt

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/acme"

	"aisense/internal/config"
	"aisense/internal/engine"
	"aisense/internal/secret"
	"aisense/internal/trace"
)

var client = &http.Client{Timeout: 30 * time.Second}

// After a failure it waits: certificate servers lock out whoever asks too often.
const retry = 6 * time.Hour

// Status is what the page shows.
type Status struct {
	Domain  string    `json:"domain,omitempty"`
	Expires time.Time `json:"expires,omitzero"`
	Error   string    `json:"error,omitempty"`
	Tried   time.Time `json:"tried,omitzero"`
	Working bool      `json:"working,omitempty"`
}

type kept struct {
	Domain, Directory string
	Cert, Key         []byte // PEM
	Error             string
	Tried             time.Time
}

type Manager struct {
	mu      sync.Mutex
	dir     string
	k       kept
	working bool
	kick    chan struct{}
	// Install puts the pair where the admin page takes it from, if it is not
	// there already.
	Install func(cert, key []byte) error
	// Wait lets a new DNS record reach the servers of the domain.
	Wait func(ctx context.Context, name, value string)
}

// Open reads what was kept in dir.
func Open(dir string, install func(cert, key []byte) error) *Manager {
	m := &Manager{dir: dir, kick: make(chan struct{}, 1), Install: install, Wait: wait}
	if b, err := os.ReadFile(m.path()); err == nil {
		json.Unmarshal(b, &m.k)
		if k, err := secret.Open("certificate key", string(m.k.Key)); err == nil {
			m.k.Key = []byte(k)
		}
	}
	return m
}

func (m *Manager) path() string { return filepath.Join(m.dir, "letsencrypt.json") }

func (m *Manager) save() {
	c := m.k
	c.Key = []byte(secret.Seal("certificate key", string(c.Key)))
	b, _ := json.Marshal(c)
	if err := engine.WriteFile(m.path(), b, 0o600); err != nil {
		trace.Errorf("Let's Encrypt: %v", err)
	}
}

func leaf(cert []byte) *x509.Certificate {
	if p, _ := pem.Decode(cert); p != nil {
		if c, err := x509.ParseCertificate(p.Bytes); err == nil {
			return c
		}
	}
	return nil
}

// due says whether a new certificate is needed: none, for another name or
// server, or with less than a third of its life left.
func (k *kept) due(a config.ACME, now time.Time) bool {
	c := leaf(k.Cert)
	return c == nil || k.Domain != a.Domain || k.Directory != a.DirectoryURL() || now.After(c.NotAfter.Add(-c.NotAfter.Sub(c.NotBefore)/3))
}

// Pass does what is needed now. force asks again although it failed a moment ago.
func (m *Manager) Pass(ctx context.Context, a config.ACME, now time.Time, force bool) {
	if !a.Enabled || secret.Sealed(a.Token) {
		return
	}
	m.mu.Lock()
	k := m.k
	due := k.due(a, now)
	soon := k.Error != "" && k.Domain == a.Domain && k.Directory == a.DirectoryURL() && now.Sub(k.Tried) < retry
	if due && (!soon || force) {
		m.working = true
	}
	start := m.working
	m.mu.Unlock()
	if start {
		cert, key, err := m.issue(ctx, a)
		m.mu.Lock()
		m.working = false
		m.k.Tried = now
		if err != nil {
			m.k.Error = err.Error()
			if m.k.Domain != a.Domain || m.k.Directory != a.DirectoryURL() {
				m.k.Cert, m.k.Key = nil, nil
				m.k.Domain, m.k.Directory = a.Domain, a.DirectoryURL()
			}
			trace.Errorf("Let's Encrypt, %s: %v", a.Domain, err)
		} else {
			m.k = kept{Domain: a.Domain, Directory: a.DirectoryURL(), Cert: cert, Key: key, Tried: now}
			trace.Warnf("Let's Encrypt: a new certificate for %s", a.Domain)
		}
		m.save()
		m.mu.Unlock()
	}
	m.mu.Lock()
	k = m.k
	m.mu.Unlock()
	// Also after a restore or a change by hand: the one in use is this one.
	if k.Domain == a.Domain && len(k.Cert) > 0 {
		if c := leaf(k.Cert); c != nil && now.Before(c.NotAfter) {
			if err := m.Install(k.Cert, k.Key); err != nil {
				trace.Errorf("Let's Encrypt: the certificate could not be installed: %v", err)
			}
		}
	}
}

func (m *Manager) accountKey() (crypto.Signer, error) {
	path := filepath.Join(m.dir, "letsencrypt-account.key")
	if b, err := os.ReadFile(path); err == nil {
		if s, err := secret.Open("certificate account", string(b)); err == nil {
			if p, _ := pem.Decode([]byte(s)); p != nil {
				if k, err := x509.ParseECPrivateKey(p.Bytes); err == nil {
					return k, nil
				}
			}
		}
	}
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	b, err := x509.MarshalECPrivateKey(k)
	if err != nil {
		return nil, err
	}
	return k, engine.WriteFile(path, []byte(secret.Seal("certificate account", string(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: b})))), 0o600)
}

func (m *Manager) issue(ctx context.Context, a config.ACME) (cert, key []byte, err error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	account, err := m.accountKey()
	if err != nil {
		return nil, nil, err
	}
	c := &acme.Client{Key: account, DirectoryURL: a.DirectoryURL(), HTTPClient: client, UserAgent: "AiSense"}
	who := &acme.Account{}
	if a.Email != "" {
		who.Contact = []string{"mailto:" + a.Email}
	}
	if _, err := c.Register(ctx, who, acme.AcceptTOS); err != nil && !errors.Is(err, acme.ErrAccountAlreadyExists) {
		return nil, nil, fmt.Errorf("signing up at the certificate server: %w", err)
	}
	order, err := c.AuthorizeOrder(ctx, acme.DomainIDs(a.Domain))
	if err != nil {
		return nil, nil, fmt.Errorf("asking for the certificate: %w", err)
	}
	for _, u := range order.AuthzURLs {
		z, err := c.GetAuthorization(ctx, u)
		if err != nil {
			return nil, nil, err
		}
		if z.Status == acme.StatusValid {
			continue
		}
		i := slices.IndexFunc(z.Challenges, func(x *acme.Challenge) bool { return x.Type == "dns-01" })
		if i < 0 {
			return nil, nil, errors.New("the certificate server offers no proof by DNS")
		}
		value, err := c.DNS01ChallengeRecord(z.Challenges[i].Token)
		if err != nil {
			return nil, nil, err
		}
		name := "_acme-challenge." + strings.TrimPrefix(a.Domain, "*.")
		remove, err := record(ctx, a, name, value)
		if err != nil {
			return nil, nil, fmt.Errorf("writing the DNS record: %w", err)
		}
		defer func() {
			after, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			if err := remove(after); err != nil {
				trace.Warnf("Let's Encrypt: the record %s stays in the DNS: %v", name, err)
			}
		}()
		m.Wait(ctx, name, value)
		if _, err := c.Accept(ctx, z.Challenges[i]); err != nil {
			return nil, nil, err
		}
		if _, err := c.WaitAuthorization(ctx, z.URI); err != nil {
			return nil, nil, fmt.Errorf("the name could not be proven: %w", err)
		}
	}
	if _, err := c.WaitOrder(ctx, order.URI); err != nil {
		return nil, nil, err
	}
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	csr, err := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{DNSNames: []string{a.Domain}}, private)
	if err != nil {
		return nil, nil, err
	}
	chain, _, err := c.CreateOrderCert(ctx, order.FinalizeURL, csr, true)
	if err != nil {
		// The library looks for the order at an address a server need not send
		// again with its last answer; the one from the start is as good.
		if o, e := c.WaitOrder(ctx, order.URI); e == nil && o.CertURL != "" {
			chain, err = c.FetchCert(ctx, o.CertURL, true)
		}
	}
	if err != nil {
		return nil, nil, fmt.Errorf("fetching the certificate: %w", err)
	}
	for _, der := range chain {
		cert = append(cert, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})...)
	}
	b, err := x509.MarshalPKCS8PrivateKey(private)
	if err != nil {
		return nil, nil, err
	}
	key = pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: b})
	if _, err := tls.X509KeyPair(cert, key); err != nil {
		return nil, nil, fmt.Errorf("the certificate that arrived is not usable: %w", err)
	}
	return cert, key, nil
}

// wait asks the servers of the domain themselves until they know the record; a
// resolver on the way might remember that there was none.
func wait(ctx context.Context, name, value string) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	sleep := func(d time.Duration) {
		select {
		case <-ctx.Done():
		case <-time.After(d):
		}
	}
	var servers []*net.NS
	for zone := name; len(servers) == 0 && strings.Contains(zone, "."); _, zone, _ = strings.Cut(zone, ".") {
		servers, _ = net.DefaultResolver.LookupNS(ctx, zone)
	}
	if len(servers) == 0 {
		sleep(20 * time.Second)
		return
	}
	r := &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, network, net.JoinHostPort(strings.TrimSuffix(servers[0].Host, "."), "53"))
	}}
	for ctx.Err() == nil {
		if l, _ := r.LookupTXT(ctx, name+"."); slices.Contains(l, value) {
			sleep(5 * time.Second) // the other servers of the domain
			return
		}
		sleep(5 * time.Second)
	}
}

// Now asks for a try at once.
func (m *Manager) Now() {
	select {
	case m.kick <- struct{}{}:
	default:
	}
}

// Loop keeps the certificate until ctx ends.
func (m *Manager) Loop(ctx context.Context, live func() *config.Config) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		force := false
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-m.kick:
			force = true
		}
		m.Pass(ctx, live().ACME, time.Now(), force)
	}
}

func (m *Manager) Status(a config.ACME) Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := Status{Working: m.working}
	if m.k.Domain == a.Domain {
		s.Domain, s.Error, s.Tried = m.k.Domain, m.k.Error, m.k.Tried
		if c := leaf(m.k.Cert); c != nil {
			s.Expires = c.NotAfter
		}
	}
	return s
}
