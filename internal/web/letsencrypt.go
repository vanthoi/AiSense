package web

import (
	"bytes"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"aisense/internal/engine"
	"aisense/internal/letsencrypt"
)

// certMu keeps the two files of the certificate from being read half replaced,
// which would look like a damaged pair and get a new one made over it.
var certMu sync.Mutex

// InstallCertificate puts a pair in place unless it is there already.
func InstallCertificate(dir string, cert, key []byte) error {
	certMu.Lock()
	defer certMu.Unlock()
	crt, k := filepath.Join(dir, "server.crt"), filepath.Join(dir, "server.key")
	a, _ := os.ReadFile(crt)
	b, _ := os.ReadFile(k)
	if bytes.Equal(a, cert) && bytes.Equal(b, key) {
		return nil
	}
	return errors.Join(engine.WriteFile(k, key, 0o600), engine.WriteFile(crt, cert, 0o644))
}

func (s *Server) letsencryptRoutes(api func(string, handler)) {
	api("GET /api/letsencrypt", func(*http.Request) (any, error) {
		if s.LetsEncrypt == nil {
			return letsencrypt.Status{}, nil
		}
		return s.LetsEncrypt.Status(s.live().ACME), nil
	})
	api("POST /api/letsencrypt", func(*http.Request) (any, error) {
		if s.LetsEncrypt == nil || !s.live().ACME.Enabled {
			return nil, errors.New("turn Let's Encrypt on and apply first")
		}
		s.LetsEncrypt.Now()
		return true, nil
	})
}
