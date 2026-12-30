package web

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"aisense/internal/engine"
	"aisense/internal/trace"
)

// Who has read what the assistant sends to the AI company, and agreed.
var consentMu sync.Mutex

func (s *Server) consentFile() string {
	return filepath.Join(filepath.Dir(s.SeenFile), "ai-consent.json")
}

func (s *Server) consented() (l []string) {
	b, err := os.ReadFile(s.consentFile())
	if err == nil {
		err = json.Unmarshal(b, &l)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		trace.Warnf("assistant consent: %v", err)
	}
	return l
}

func (s *Server) aiAgreed(name string) bool {
	consentMu.Lock()
	defer consentMu.Unlock()
	return slices.Contains(s.consented(), name)
}

func (s *Server) aiAgree(name string, yes bool) error {
	consentMu.Lock()
	defer consentMu.Unlock()
	l := s.consented()
	if slices.Contains(l, name) == yes {
		return nil
	}
	if yes {
		l = append(l, name)
	} else {
		l = slices.DeleteFunc(l, func(x string) bool { return x == name })
	}
	b, err := json.Marshal(l)
	if err != nil {
		return err
	}
	return engine.WriteFile(s.consentFile(), b, 0o600)
}
