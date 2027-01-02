package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"aisense/internal/backup"
)

func (s *Server) backup(r *http.Request) (any, error) {
	var in struct{ Admin, Password string }
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return nil, err
	}
	s.auth.hashing.Lock()
	defer s.auth.hashing.Unlock()
	// A backup holds every password, so an open browser is not enough to get one.
	if _, ok := s.identify(who(r).Name, in.Admin); !ok {
		return nil, errors.New("the current password is wrong")
	}
	content, err := s.content()
	if err != nil {
		return nil, err
	}
	b, err := backup.Seal(content, in.Password, s.Plugins.Version)
	if err != nil {
		return nil, err
	}
	log.Printf("backup downloaded from %s", from(r))
	return json.RawMessage(b), nil
}

// restore puts the config into the draft; plugins and the API key, which are
// not part of the draft, are put in place at once.
func (s *Server) restore(r *http.Request) (any, error) {
	var in struct{ File, Password string }
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return nil, err
	}
	return s.load(r, []byte(in.File), in.Password)
}

// load restores a backup file.
func (s *Server) load(r *http.Request, file []byte, password string) (any, error) {
	s.auth.hashing.Lock()
	c, err := backup.Open(file, password)
	s.auth.hashing.Unlock()
	if err != nil {
		return nil, err
	}
	notes, err := s.Eng.Restore(c.Config)
	if err != nil {
		return nil, err
	}
	log.Printf("backup loaded into the draft from %s", from(r))
	if len(c.AIKeys) > 0 {
		if err := s.AI.Restore(c.AIProvider, c.AIKeys, c.AIModels); err != nil {
			notes = append(notes, fmt.Sprintf("AI assistant keys: %v", err))
		}
	} else if c.ClaudeKey != "" { // a backup of an older version
		if err := s.AI.SetKey(c.ClaudeKey); err != nil {
			notes = append(notes, fmt.Sprintf("Claude API key: %v", err))
		}
	}
	s.Eng.RestoreVouchers(c.Vouchers)
	skipped, err := s.Users.Restore(c.Users)
	s.accountsChanged()
	if err != nil {
		notes = append(notes, fmt.Sprintf("Users were not restored completely: %v", err))
	}
	if len(skipped) > 0 {
		notes = append(notes, fmt.Sprintf("These users exist on this machine and were kept as they are: %s", strings.Join(skipped, ", ")))
	}
	// Like the keys, this is not part of the draft: it is in place at once.
	// A backup of an older version has none, and what is here stays.
	if c.Monitoring != nil && s.Activity != nil {
		if err := s.Activity.Import(c.Monitoring); err != nil {
			notes = append(notes, fmt.Sprintf("Sites, apps and device names: %v", err))
		}
	}
	if len(c.Guests) > 0 && s.Guests != nil {
		if err := s.Guests.Import(c.Guests); err != nil {
			notes = append(notes, fmt.Sprintf("New devices and guests: %v", err))
		}
	}
	if len(c.Announced) > 0 && s.Announced != nil {
		s.Announced.Import(c.Announced)
	}
	for _, p := range c.Plugins {
		if err := s.Plugins.Restore(p, func(pkgs []string) error { return s.installForPluginCounted(r, pkgs) }); err != nil {
			notes = append(notes, fmt.Sprintf("plugin %s: %v", p.Name, err))
		}
	}
	return map[string]any{"notes": append([]string{}, notes...)}, nil
}
