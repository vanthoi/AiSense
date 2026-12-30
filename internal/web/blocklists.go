package web

import (
	"cmp"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"aisense/internal/blocklist"
	"aisense/internal/netlog"
)

func (s *Server) blocklistRoutes(api func(string, handler)) {
	api("GET /api/blocklists", func(*http.Request) (any, error) { return s.Eng.BlockStatus(), nil })
	api("GET /api/blocklists/report", s.blockReport)
	api("POST /api/blocklists/{id}/update", func(r *http.Request) (any, error) {
		log.Printf("block list %.20q downloaded by hand from %s", r.PathValue("id"), from(r))
		return true, s.Eng.UpdateBlocklist(r.Context(), r.PathValue("id"))
	})
}

type blockReport struct {
	Addresses []located        `json:"addresses"` // newest first
	Names     []blocklist.Hit  `json:"names"`     // newest first
	Count     map[string]int   `json:"count"`     // addresses, names
	ByList    map[string]int   `json:"by_list"`
	Top       map[string][]top `json:"top"` // outside, machines, names, countries
	Timeline  []slot           `json:"timeline"`
}

// located is a line of the firewall log with the country of the far end.
type located struct {
	netlog.Entry
	Country string `json:"country,omitempty"`
}

type top struct {
	Key     string `json:"key"`
	Count   int    `json:"count"`
	Country string `json:"country,omitempty"` // of an outside address
}

// slot is one bar of the graph over time.
type slot struct {
	Time      time.Time `json:"time"` // its start
	Addresses int       `json:"addresses"`
	Names     int       `json:"names"`
}

func ranked(m map[string]int) []top {
	l := make([]top, 0, len(m))
	for k, n := range m {
		l = append(l, top{Key: k, Count: n})
	}
	slices.SortFunc(l, func(a, b top) int { return cmp.Or(b.Count-a.Count, strings.Compare(a.Key, b.Key)) })
	return l[:min(len(l), 10)]
}

// blockReport tells what the lists stopped. Addresses come from the firewall
// log, which keeps a few lines a second per list; the counters of a list are
// exact.
func (s *Server) blockReport(r *http.Request) (any, error) {
	const shown = 300
	mins, _ := strconv.Atoi(r.URL.Query().Get("minutes"))
	if mins < 1 || mins > 10080 {
		mins = 1440
	}
	now := time.Now()
	since := now.Add(-time.Duration(mins) * time.Minute)
	slots := make([]slot, 48)
	width := now.Sub(since) / time.Duration(len(slots))
	for i := range slots {
		slots[i].Time = since.Add(time.Duration(i) * width)
	}
	at := func(t time.Time) *slot { return &slots[max(0, min(int(t.Sub(since)/width), len(slots)-1))] }
	all, _ := s.Logs.Query(netlog.Filter{Since: since, Limit: 1 << 30})
	wans := map[string]bool{}
	for _, i := range s.live().WANs() {
		wans[i.L3()] = true
	}
	out := blockReport{Addresses: []located{}, Names: []blocklist.Hit{}, ByList: map[string]int{}, Top: map[string][]top{}}
	outside, machines, names := map[string]int{}, map[string]int{}, map[string]int{}
	ips := 0
	countries := map[string]int{}
	for _, e := range all {
		id, ok := strings.CutPrefix(e.Rule, "list_")
		if !ok {
			continue
		}
		ips++
		at(e.Time).Addresses++
		out.ByList[id]++
		far := e.Dst
		if wans[e.In] {
			far = e.Src
		} else {
			machines[e.Src]++
		}
		outside[far]++
		cc := s.Eng.Geo.Country(far)
		if cc != "" {
			countries[cc]++
		}
		if len(out.Addresses) < shown {
			out.Addresses = append(out.Addresses, located{e, cc})
		}
	}
	hits := s.Eng.Lists.Hits(since)
	for _, h := range slices.Backward(hits) {
		out.ByList[h.List]++
		names[h.Name]++
		at(h.Time).Names++
		machines[h.Client]++
		if len(out.Names) < shown {
			out.Names = append(out.Names, h)
		}
	}
	out.Count = map[string]int{"addresses": ips, "names": len(hits)}
	out.Top["outside"], out.Top["machines"], out.Top["names"] = ranked(outside), ranked(machines), ranked(names)
	out.Top["countries"] = ranked(countries)
	for i := range out.Top["outside"] {
		out.Top["outside"][i].Country = s.Eng.Geo.Country(out.Top["outside"][i].Key)
	}
	out.Timeline = slots
	return out, nil
}
