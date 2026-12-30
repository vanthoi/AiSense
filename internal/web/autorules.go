package web

import (
	"net/http"
	"slices"
	"strings"

	"aisense/internal/compile"
)

// autoRules is what the firewall does by itself, to be shown beside the rules of
// the person. From the rules in force, not the draft.
func (s *Server) autoRules(*http.Request) (any, error) {
	c, rs := s.Eng.Live()
	list := compile.Automatic(rs)
	for i := range list {
		list[i].Ifaces = []string{}
		for _, f := range c.Interfaces {
			if slices.Contains(list[i].Devices, f.L3()) {
				list[i].Ifaces = append(list[i].Ifaces, f.ID)
			}
		}
		// The tunnels have a device and no interface of their own.
		if len(list[i].Ifaces) == 0 {
			list[i].Ifaces = append(list[i].Ifaces, list[i].Devices...)
		}
	}
	return mergeAuto(list), nil
}

// mergeAuto makes one row of rules that say the same to the person: the same
// thing on several interfaces, or one thing written as two rules.
func mergeAuto(list []compile.Auto) []compile.Auto {
	out := []compile.Auto{}
	at := map[string]int{}
	for _, a := range list {
		k := strings.Join([]string{a.Where, a.Action, a.Proto, a.Source, a.Dest, a.Port, a.To, a.Why, a.Line}, "\x00")
		n, seen := at[k]
		if !seen {
			at[k] = len(out)
			out = append(out, a)
			continue
		}
		// One that holds for every interface takes in the others.
		if len(a.Ifaces) == 0 || len(out[n].Ifaces) == 0 {
			out[n].Ifaces = []string{}
			continue
		}
		for _, i := range a.Ifaces {
			if !slices.Contains(out[n].Ifaces, i) {
				out[n].Ifaces = append(out[n].Ifaces, i)
			}
		}
	}
	return out
}
