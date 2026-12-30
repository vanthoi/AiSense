package web

import (
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"slices"
	"strings"
	"time"

	"aisense/internal/activity"
	"aisense/internal/diag"
)

// Which sites and apps each device asks for. It tells a lot about people, so
// only an administrator sees or changes it.
func (s *Server) activityRoutes(full func(string, handler)) {
	full("POST /api/activity", func(r *http.Request) (any, error) {
		var in struct {
			Enabled bool `json:"enabled"`
			Days    int  `json:"keep_days"`
			Warn    int  `json:"warn_upload_mb"` // 0: stays as it is
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			return nil, err
		}
		if err := s.Activity.Set(in.Enabled, in.Days, s.Eng.Time()); err != nil {
			return nil, err
		}
		if in.Warn != 0 {
			if err := s.Activity.SetLimit(in.Warn); err != nil {
				return nil, err
			}
		}
		log.Printf("sites and apps: counting %v, %d days kept, set from %s", in.Enabled, in.Days, from(r))
		return true, nil
	})
	full("POST /api/activity/block", func(r *http.Request) (any, error) {
		var in struct {
			activity.Block
			Minutes int `json:"minutes"` // 0: until lifted; -1: the rest of today
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			return nil, err
		}
		now := s.Eng.Time()
		switch {
		case in.Minutes == -1:
			in.Until = time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location()).Unix()
		case in.Minutes > 0 && in.Minutes <= 60*24*31:
			in.Until = now.Add(time.Duration(in.Minutes) * time.Minute).Unix()
		case in.Minutes == 0:
			in.Until = 0
		default:
			return nil, errors.New("choose how long")
		}
		if err := s.Activity.AddBlock(in.Block); err != nil {
			return nil, err
		}
		log.Printf("sites and apps: %q blocked for %q, %s-%s, set from %s", in.Site, in.MAC, in.From, in.To, from(r))
		return true, nil
	})
	full("DELETE /api/activity/block", func(r *http.Request) (any, error) {
		id := r.URL.Query().Get("id")
		log.Printf("sites and apps: block %q lifted from %s", id, from(r))
		return true, s.Activity.RemoveBlock(id)
	})
	full("POST /api/devices/kind", func(r *http.Request) (any, error) {
		var in struct {
			MAC  string  `json:"mac"`
			Kind string  `json:"kind"`
			Name *string `json:"name"` // not sent: stays as it is
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			return nil, err
		}
		mac, err := net.ParseMAC(in.MAC)
		if err != nil || in.Kind != "" && !slices.Contains(kindNames, in.Kind) {
			return nil, errors.New("there is no such device or kind")
		}
		if in.Name != nil {
			if err := s.Activity.SetName(mac.String(), *in.Name); err != nil {
				return nil, err
			}
		}
		return true, s.Activity.SetKind(mac.String(), in.Kind)
	})
	full("DELETE /api/activity", func(r *http.Request) (any, error) {
		log.Printf("sites and apps: counts deleted from %s", from(r))
		return true, s.Activity.Clear()
	})
}

func (s *Server) activityView(r *http.Request) (any, error) {
	if !who(r).Admin { // reading is otherwise open to every account
		return nil, errViewOnly
	}
	if s.Activity == nil {
		return nil, errors.New("sites and apps are not available")
	}
	days := map[string]int{"today": 1, "week": 7, "month": 31}[r.URL.Query().Get("period")]
	if days == 0 {
		return nil, errors.New("there is no such period")
	}
	on, keep := s.Activity.Settings()
	type row struct {
		activity.Device
		Name   string `json:"name,omitempty"`
		IP     string `json:"ip,omitempty"`
		Vendor string `json:"vendor,omitempty"`
	}
	names := s.machineNames()
	near, _ := diag.Neighbors(r.Context()) // without them rows carry no address
	at := map[string]string{}
	for _, n := range near {
		if mac := strings.ToLower(n.MAC); at[mac] == "" || !strings.Contains(n.IP, ":") {
			at[mac] = n.IP
		}
	}
	rows := []row{}
	report := s.Activity.Report(days, s.Eng.Time(), r.URL.Query().Get("device"))
	macs := []string{}
	for _, d := range report {
		macs = append(macs, d.Key)
	}
	made := vendors(macs)
	for _, d := range report {
		rows = append(rows, row{d, names[d.Key], at[d.Key], made[d.Key]})
	}
	type block struct {
		activity.Block
		Name string `json:"name,omitempty"`
	}
	blocks := []block{}
	for _, b := range s.Activity.Blocks() {
		blocks = append(blocks, block{b, names[b.MAC]})
	}
	return map[string]any{"enabled": on, "keep_days": keep, "size": s.Activity.Size(), "devices": rows, "blocks": blocks, "warn_upload_mb": s.Activity.Limit()}, nil
}
