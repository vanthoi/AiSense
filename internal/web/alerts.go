package web

import (
	"aisense/internal/snapshot"
	"cmp"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"aisense/internal/engine"
	"aisense/internal/guests"
	"aisense/internal/sysinfo"
	"aisense/internal/trace"
)

// alert is one thing behind the bell at the top of the page: only what is
// dangerous to the machine or to the network, never ordinary news.
type alert struct {
	Text   string    `json:"text"`
	Detail string    `json:"detail,omitempty"`
	Page   string    `json:"page"`          // where to look or act
	Time   time.Time `json:"time,omitzero"` // of an event; none for what still is so
}

// serious are the events that ring even when AiSense has put them right.
var serious = map[string]string{ // what happened -> page
	"A machine inside your network guesses passwords":                           "protect",
	"Rules in the kernel were changed outside AiSense":                          "integrity",
	"The AiSense rule table is missing or unreadable":                           "integrity",
	"The rule file used at boot was changed or deleted":                         "integrity",
	"The block lists in the kernel were changed outside AiSense":                "integrity",
	"The configuration file was damaged or deleted":                             "integrity",
	"The machine stopped without shutting down":                                 "logs",
	"The firewall program failed at the start of the machine, a spare was used": "logs",
	"An update of AiSense did not work, the previous version is back":           "updates",
}

const alertsKept = 7 * 24 * time.Hour

func (s *Server) alerts(incidents []engine.Incident, st sysinfo.Status, now time.Time) []alert {
	out := []alert{}
	if s.Watch {
		for _, x := range s.machineTrouble() {
			page := "logs"
			if strings.Contains(x, "S.M.A.R.T.") {
				page = "smart"
			}
			out = append(out, alert{Text: x, Page: page})
		}
		for _, x := range s.strangeKeys() {
			out = append(out, alert{Text: x, Page: "ssh"})
		}
	}
	if st.StatesMax > 0 && st.States*5 >= st.StatesMax*4 {
		out = append(out, alert{Text: "The table of open connections is almost full: a machine may be infected, or under attack.", Page: "logs"})
	}
	// What changes from minute to minute is read now, not at the last look.
	if st.MemTotal > 0 && st.MemUsed*100 >= st.MemTotal*95 {
		out = append(out, alert{Text: "The memory is almost full. Programs may be stopped: turn off a service that needs much memory.", Page: "monitor"})
	}
	if st.Machine.Temp >= 85 {
		out = append(out, alert{Text: "The processor is very hot. Check the fan, and give the machine air.", Page: "monitor"})
	}
	if s.Eng != nil {
		live, _ := s.Eng.Live()
		for _, x := range clashes(live, st) {
			out = append(out, alert{Text: x, Page: "assign"})
		}
	}
	seen := s.alertsSeen()
	if s.Activity != nil {
		names := map[string]string{}
		for _, w := range s.Activity.Warnings() { // newest first
			if w.Time.After(seen) && now.Sub(w.Time) < alertsKept {
				if len(names) == 0 {
					names = s.machineNames()
				}
				out = append(out, alert{Text: w.Text(cmp.Or(names[w.MAC], w.MAC)), Page: "monitor", Time: w.Time})
			}
		}
	}
	if s.Guests != nil && s.Eng != nil {
		if live, _ := s.Eng.Live(); live.Guests.Enabled && !live.Guests.Quiet {
			for _, d := range s.Guests.List() {
				if (d.Status == guests.New || d.Status == guests.Guest) && d.First.After(seen) && now.Sub(d.First) < alertsKept {
					out = append(out, alert{Text: "New device on the network: " + deviceName(d), Page: "guests", Time: d.First})
				}
			}
		}
	}
	var told []string
	for _, i := range incidents { // newest first
		page, ok := serious[i.What]
		if !ok && !i.Fixed { // what could not be put right
			page, ok = "integrity", true
		}
		if ok && i.Time.After(seen) && now.Sub(i.Time) < alertsKept && !slices.Contains(told, i.What) {
			told = append(told, i.What)
			out = append(out, alert{Text: i.What, Detail: i.Detail, Page: page, Time: i.Time})
		}
	}
	return out
}

func (s *Server) alertsSeen() time.Time {
	b, _ := os.ReadFile(s.SeenFile)
	n, _ := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
	return time.Unix(0, n)
}

// seeAlerts takes the events listed so far off the bell. What still is so stays.
func (s *Server) seeAlerts(*http.Request) (any, error) {
	err := snapshot.WriteFile(s.SeenFile, []byte(strconv.FormatInt(time.Now().UnixNano(), 10)), 0o600)
	if err != nil {
		trace.Errorf("%v", err)
	}
	return true, err
}
