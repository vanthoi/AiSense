package web

import (
	"encoding/json"
	"log"
	"net/http"
	"slices"
	"strings"

	"aisense/internal/config"
	"aisense/internal/pfsense"
)

// importPfsense reads a config.xml of pfSense. Without choices it only says
// which interfaces there are; with choices it says what would be taken over,
// and with Load it puts that into the draft.
func (s *Server) importPfsense(r *http.Request) (any, error) {
	var in struct {
		File   string
		Choose map[string]string
		Load   bool
		Rev    int
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return nil, err
	}
	f, err := pfsense.Read([]byte(in.File))
	if err != nil {
		return nil, err
	}
	draft := s.Eng.Draft()
	// The configuration names only the cards in use: the others are read from
	// the machine, to be offered as well.
	with := draft.Clone()
	if live, err := s.Eng.Cards(); err == nil {
		for _, k := range live {
			used := slices.ContainsFunc(with.Interfaces, func(i config.Interface) bool { return strings.EqualFold(i.MAC, k.MAC) }) ||
				slices.ContainsFunc(with.Cards, func(x config.Card) bool { return strings.EqualFold(x.MAC, k.MAC) })
			if !used && !k.WiFi && k.Problem == "" {
				with.Cards = append(with.Cards, config.Card{MAC: k.MAC, Device: k.Name})
			}
		}
	}
	out := map[string]any{"ports": f.Ports(with)}
	if in.Choose == nil {
		return out, nil
	}
	c, report, err := f.Import(draft, in.Choose)
	if err != nil {
		return nil, err
	}
	if in.Load {
		if err := s.Eng.SetDraft(c, in.Rev); err != nil {
			return nil, err
		}
		log.Printf("pfSense configuration imported into the draft from %s", from(r))
	}
	out["report"] = report
	return out, nil
}
