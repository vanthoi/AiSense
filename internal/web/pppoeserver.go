package web

import (
	"encoding/json"
	"net/http"
	"os"

	"aisense/internal/pppoe"
)

// pppoeRoutes lists who is dialled in.
func (s *Server) pppoeRoutes(api func(string, handler)) {
	api("GET /api/pppoe", func(*http.Request) (any, error) {
		l := []pppoe.Client{}
		if c, _ := s.Eng.Live(); c.PPPoEServer.Enabled {
			b, err := os.ReadFile(pppoe.StatusPath)
			if err == nil {
				err = json.Unmarshal(b, &l)
			}
			if err != nil && !os.IsNotExist(err) {
				return nil, err
			}
		}
		return l, nil
	})
}
