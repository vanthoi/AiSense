package web

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"aisense/internal/compile"
	"aisense/internal/engine"
	"aisense/internal/guard"
	"aisense/internal/netlog"
)

func (s *Server) protectionState() string {
	if s.Guard == nil {
		return "off"
	}
	return s.Guard.State()
}

func (s *Server) protection(*http.Request) (any, error) {
	if s.Guard == nil {
		return nil, errors.New("attack protection is not running")
	}
	bans, err := s.Eng.Bans()
	logs, known := s.Logs.Summarize(time.Now().Add(-time.Hour)), []string{}
	for _, x := range logs.TopSources {
		if engine.Covers(bans, x.Key) {
			known = append(known, x.Key)
		}
	}
	cut := s.Eng.CutOff()
	return struct {
		guard.View
		Cut   []engine.Cut   `json:"cut"`
		Known []string       `json:"known"` // of the sources in the log, those that are blocked
		Bans  []engine.Ban   `json:"bans"`
		Logs  netlog.Summary `json:"logs"`
	}{s.Guard.View(), cut, known, bans, logs}, err
}

func (s *Server) ban(r *http.Request) (any, error) {
	var in struct {
		IP      string
		Minutes int
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return nil, errors.New("invalid request")
	}
	if err := s.Eng.Ban(in.IP, compile.BanHand, time.Duration(in.Minutes)*time.Minute); err != nil {
		return nil, err
	}
	log.Printf("address %s blocked by %s", in.IP, from(r))
	return true, nil
}

func (s *Server) quarantine(r *http.Request) (any, error) {
	var in struct {
		IP      string
		Minutes int
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return nil, errors.New("invalid request")
	}
	if err := s.Eng.Quarantine(in.IP, time.Duration(in.Minutes)*time.Minute, "Cut off by hand"); err != nil {
		return nil, err
	}
	log.Printf("device %s cut off by %s", in.IP, from(r))
	return true, nil
}

func (s *Server) letOut(r *http.Request) (any, error) {
	if err := s.Eng.Release(r.PathValue("mac")); err != nil {
		return nil, err
	}
	log.Printf("device %s let out by %s", r.PathValue("mac"), from(r))
	return true, nil
}

func (s *Server) unban(r *http.Request) (any, error) {
	if err := s.Eng.Unban(r.PathValue("ip")); err != nil {
		return nil, err
	}
	s.auth.forgive(s.sender(r.PathValue("ip")))
	if s.Logins != nil {
		s.Logins.OK(r.PathValue("ip"))
	}
	log.Printf("address %s unblocked by %s", r.PathValue("ip"), from(r))
	return true, nil
}
