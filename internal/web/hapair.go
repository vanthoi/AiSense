package web

// The two machines of a pair talk to each other over TLS 1.3 on a port of its
// own, on the link between them. Each has a key that never leaves it, and
// believes only the key whose code the administrator put in by hand. There is
// no password that could leak.

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base32"
	"encoding/pem"
	"errors"
	"io/fs"
	"math/big"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"aisense/internal/config"
	"aisense/internal/engine"
	"aisense/internal/secret"
	"aisense/internal/trace"
)

const pairPurpose = "ha-key"

// identity returns this machine's key for the pair, made on first use.
func (s *Server) identity() (tls.Certificate, error) {
	s.pair.keyMu.Lock()
	defer s.pair.keyMu.Unlock()
	if s.pair.cert.Certificate != nil {
		return s.pair.cert, nil
	}
	var none tls.Certificate
	if !secret.Ready() {
		return none, secret.ErrLocked
	}
	path := filepath.Join(filepath.Dir(s.SeenFile), "ha-key")
	var key ed25519.PrivateKey
	b, err := os.ReadFile(path)
	switch {
	case err == nil:
		text, err := secret.Open(pairPurpose, strings.TrimSpace(string(b)))
		if err != nil {
			return none, err
		}
		block, _ := pem.Decode([]byte(text))
		if block == nil {
			return none, errors.New("the key of this machine for the pair is damaged")
		}
		k, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return none, err
		}
		var ok bool
		if key, ok = k.(ed25519.PrivateKey); !ok {
			return none, errors.New("the key of this machine for the pair is damaged")
		}
	case errors.Is(err, fs.ErrNotExist):
		if _, key, err = ed25519.GenerateKey(rand.Reader); err != nil {
			return none, err
		}
		der, err := x509.MarshalPKCS8PrivateKey(key)
		if err != nil {
			return none, err
		}
		text := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
		if err := engine.WriteFile(path, []byte(secret.Seal(pairPurpose, text)+"\n"), 0o600); err != nil {
			return none, err
		}
	default:
		return none, err
	}
	// The other one knows the key itself: neither name nor dates are looked at.
	t := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "aisense-ha"},
		NotBefore: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), NotAfter: time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC),
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}}
	der, err := x509.CreateCertificate(rand.Reader, t, t, key.Public(), key)
	if err != nil {
		return none, err
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		return none, err
	}
	s.pair.cert = tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf}
	return s.pair.cert, nil
}

// codeOf names a key: what the administrator copies to the other machine.
func codeOf(c *x509.Certificate) string {
	sum := sha256.Sum256(c.RawSubjectPublicKeyInfo)
	s := base32.StdEncoding.EncodeToString(sum[:20]) // 32 characters
	var parts []string
	for ; len(s) > 0; s = s[4:] {
		parts = append(parts, s[:4])
	}
	return strings.Join(parts, "-")
}

// pairCode is the code of this machine, "" when it cannot be made.
func (s *Server) pairCode() string {
	cert, err := s.identity()
	if err != nil {
		trace.Errorf("high availability: the key of this machine: %v", err)
		return ""
	}
	return codeOf(cert.Leaf)
}

var errUnpaired = errors.New("the two machines are not paired: put the code of the other machine in on this one, and this one's on the other")

// isPeer says whether the other end of a connection holds the key paired with.
func isPeer(cs *tls.ConnectionState, c *config.Config) bool {
	return cs != nil && c.HA.PeerKey != "" && len(cs.PeerCertificates) > 0 && codeOf(cs.PeerCertificates[0]) == c.HA.PeerKey
}

// peerClient talks to the other machine of the pair and to nothing else.
func (s *Server) peerClient(c *config.Config, timeout time.Duration) (*http.Client, error) {
	if c.HA.PeerKey == "" {
		return nil, errUnpaired
	}
	cert, err := s.identity()
	if err != nil {
		return nil, err
	}
	return &http.Client{Timeout: timeout, Transport: &http.Transport{
		TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{cert},
			InsecureSkipVerify: true, // replaced by the check of the key below
			VerifyConnection: func(cs tls.ConnectionState) error {
				if !isPeer(&cs, c) {
					return errors.New("the other machine does not have the key that was paired with")
				}
				return nil
			}},
		TLSHandshakeTimeout: 10 * time.Second,
		DialContext:         (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
		DisableKeepAlives:   true,
	}}, nil
}

func (s *Server) peerURL(c *config.Config) string {
	port := s.PeerPort
	if port == 0 {
		port = config.PairPort
	}
	return "https://" + net.JoinHostPort(c.HA.Peer, strconv.Itoa(port)) + "/api/ha/"
}

// pairHandler is all the other machine can reach.
func (s *Server) pairHandler() http.Handler {
	mux := http.NewServeMux()
	on := func(pattern string, h func(http.ResponseWriter, *http.Request) (any, error)) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			v, err := h(w, r)
			reply(w, v, err)
		})
	}
	only := func(h handler) func(http.ResponseWriter, *http.Request) (any, error) {
		return func(_ http.ResponseWriter, r *http.Request) (any, error) { return h(r) }
	}
	on("GET /api/ha/challenge", only(s.haChallenge))
	on("GET /api/ha/peer", only(s.haAnswer))
	on("GET /api/ha/settings", only(s.haSettings))
	on("POST /api/ha/sync", s.haReceive)
	return mux
}

func (s *Server) pairTLS() (*tls.Config, error) {
	cert, err := s.identity()
	if err != nil {
		return nil, err
	}
	// Any certificate is taken in: who it is, the handlers check against the code.
	return &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{cert}, ClientAuth: tls.RequireAnyClientCert}, nil
}

// servePair listens on the link between the two while this machine is one of a
// pair.
func (s *Server) servePair(ctx context.Context) {
	var srv *http.Server
	var at, failed string
	stop := func() {
		if srv != nil {
			srv.Close()
			srv, at = nil, ""
		}
	}
	defer stop()
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	for {
		want := ""
		if c, err := s.Eng.Confirmed(); err == nil && c.HA.Enabled {
			if i := c.Iface(c.HA.Interface); i != nil {
				if p, err := netip.ParsePrefix(i.Address); err == nil {
					want = net.JoinHostPort(p.Addr().String(), strconv.Itoa(config.PairPort))
				}
			}
		}
		if want != at {
			stop()
		}
		if want != "" && srv == nil {
			conf, err := s.pairTLS()
			var l net.Listener
			if err == nil {
				l, err = net.Listen("tcp", want)
			}
			if err != nil {
				if err.Error() != failed {
					trace.Warnf("high availability: cannot listen for the other machine: %v", err)
					failed = err.Error()
				}
			} else {
				srv, at, failed = &http.Server{Handler: s.pairHandler(), TLSConfig: conf, ReadHeaderTimeout: 10 * time.Second,
					ReadTimeout: time.Minute, WriteTimeout: 3 * time.Minute}, want, ""
				go srv.ServeTLS(l, "", "")
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
