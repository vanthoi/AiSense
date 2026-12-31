package web

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"

	"aisense/internal/engine"
)

// haState says what this machine of a pair is doing.
func (s *Server) haState(*http.Request) (any, error) {
	_, missing := lookProgram("keepalived")
	active := func(unit string) bool { return exec.Command("systemctl", "is-active", "--quiet", unit).Run() == nil }
	state, _ := os.ReadFile(engine.HAStateFile)
	at, problem := s.pair.status()
	peer, seen := s.pair.other()
	return map[string]any{"installed": missing == nil, "running": active("aisense-ha"), "sync": active("aisense-ha-sync"), "state": strings.TrimSpace(string(state)),
		"copied": at, "copy_error": problem, "maintenance": s.Eng.Maintenance(), "wan_lost": s.Eng.WANLost(), "peer": peer, "peer_answers": seen,
		"code": s.pairCode(), "differ": s.pair.different()}, nil
}

// haMaintenance makes this machine leave the shared addresses to the other one.
func (s *Server) haMaintenance(r *http.Request) (any, error) {
	var in struct{ On bool }
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return nil, err
	}
	log.Printf("High availability: maintenance mode %v, set from %s", in.On, from(r))
	return true, s.Eng.SetMaintenance(in.On)
}
