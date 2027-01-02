package web

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"aisense/internal/diag"
	"aisense/internal/engine"
	"aisense/internal/i18n"
	"aisense/internal/notify"
	"aisense/internal/sysinfo"
)

// watched is what was seen at the last look, to tell what is new.
type watched struct {
	started  bool
	incident time.Time
	warned   time.Time // the newest sign of a device that was told
	attack   attack
	bans     map[string]bool
	held     map[string]bool   // devices cut off, told already
	address  map[string]string // of the WANs
	disks    []notify.Problem  // of the drives, looked at once an hour
	looked   time.Time
}

// An attack is told when it starts, summed up every hour while it goes on, and
// told over after a quiet hour: neither one message that is easily missed, nor
// one for every address.
type attack struct {
	active       bool
	sent, last   time.Time
	first, total int
	list         []engine.Ban // not told yet
}

// A line names this many of the addresses blocked for one reason and counts
// the rest: a scan can bring thousands.
const listed = 10

// every is how often it is summed up, 0 never; it is over after that much quiet,
// an hour when never summed up.
func (a *attack) look(now time.Time, every time.Duration, fresh []engine.Ban) (out []string) {
	quiet := every
	if quiet == 0 {
		quiet = time.Hour
	}
	// One line for each reason, with its addresses, so that who reads it can
	// judge whether to go and look; the sum comes last, and is the subject.
	tell := func(format string) {
		var why []string
		ips := map[string][]string{}
		for _, b := range a.list {
			r := strings.TrimSpace(b.Reason)
			if ips[r] == nil {
				why = append(why, r)
			}
			ips[r] = append(ips[r], b.IP)
		}
		for _, r := range why {
			l := ips[r]
			if len(l) == 1 {
				out = append(out, fmt.Sprintf("Blocked %s: %s", l[0], r))
				continue
			}
			names := strings.Join(l[:min(len(l), listed)], ", ")
			if len(l) > listed {
				names += fmt.Sprintf(", +%d", len(l)-listed)
			}
			out = append(out, fmt.Sprintf("%d addresses blocked, %s: %s", len(l), r, names))
		}
		if len(a.list) > 1 {
			out = append(out, fmt.Sprintf(format, len(a.list)))
		}
		a.sent, a.list = now, nil
	}
	if n := len(fresh); n > 0 {
		a.last = now
		a.list = append(a.list, fresh...)
		if !a.active {
			a.active, a.first, a.total = true, n, n
			tell("%d addresses were blocked for attacking")
			return
		}
		a.total += n
	}
	if !a.active {
		return
	}
	if every > 0 && len(a.list) > 0 && now.Sub(a.sent) >= every {
		tell("The attack goes on: %d more addresses were blocked")
	}
	if now.Sub(a.last) >= quiet {
		a.active = false
		if a.total > a.first { // a single probe needs no second message
			out = append(out, fmt.Sprintf("The attack is over: %d addresses were blocked in all", a.total))
		}
	}
	return
}

// gather finds what is wrong now and what has happened since w.
func (s *Server) gather(w *watched) (problems []notify.Problem, events []notify.Event) {
	c := s.live()
	st := sysinfo.Read(c)
	bad := func(key, kind, text, over string) {
		level := notify.Warn
		if kind == "internet" && !strings.HasPrefix(key, "dns:") || kind == "services" || key == "temp" {
			level = notify.Danger
		}
		icon := ""
		switch {
		case key == "temp":
			icon = "🔥"
		case strings.HasPrefix(key, "sshkeys:"):
			icon = "🔑"
		case strings.HasPrefix(key, "dns:"):
			icon = "🔒"
		}
		problems = append(problems, notify.Problem{Key: key, Kind: kind, Text: text, Over: over, Level: level, Icon: icon})
	}
	for _, x := range s.gateways().WANs {
		if x.V4.State == "down" {
			bad("wan:"+x.ID, "internet", x.Name+" is down: no Internet through it", x.Name+" is up again")
		}
	}
	if s.Gateways != nil {
		for _, name := range s.Gateways.Unstable() {
			bad("flap:"+name, "internet", name+" keeps failing and coming back. Check its cable and modem, or ask the provider.", "")
		}
	}
	for _, i := range st.Interfaces {
		x := c.Iface(i.ID)
		if x == nil || x.Type != "wan" {
			continue
		}
		for _, a := range i.Addresses {
			p, err := netip.ParsePrefix(a)
			if err != nil || !p.Addr().Is4() {
				continue
			}
			if old := w.address[i.ID]; old != "" && old != p.Addr().String() {
				events = append(events, notify.Event{Kind: "internet", Text: fmt.Sprintf("%s has a new IP address: %s", x.Name, p.Addr()), Level: notify.Info, Icon: "🔀"})
			}
			w.address[i.ID] = p.Addr().String()
			break
		}
	}
	for _, x := range services {
		if x.Used(c) && x.ID != "dns" && x.ID != "aisense" {
			if state := unitState(x.Units[0]); state == "failed" || state == "inactive" {
				bad("service:"+x.ID, "services", fmt.Sprintf("The service %s is not running", x.Name), fmt.Sprintf("The service %s runs again", x.Name))
			}
		}
	}
	if s.Eng != nil {
		for _, x := range s.Eng.DNSTrouble() {
			bad("dns:"+x, "internet", x, "The warning about encrypted DNS is over")
		}
	}
	full := func(key, what string, used, total uint64, at uint64) {
		if total > 0 && used*100 >= total*at {
			bad(key, "resources", what+" is almost full", what+" has room again")
		}
	}
	if s.Watch {
		for _, x := range s.machineTrouble() {
			if !strings.Contains(x, "disk is") { // told by the check below
				bad("machine:"+x[:min(len(x), 20)], "resources", x, "")
			}
		}
	}
	if s.Watch {
		for _, x := range s.strangeKeys() {
			bad("sshkeys:"+x, "security", x, "")
		}
	}
	full("states", "The table of open connections", uint64(st.States), uint64(st.StatesMax), 80)
	full("disk", "The disk", st.Machine.DiskUsed, st.Machine.DiskTotal, 90)
	full("memory", "The memory", st.MemUsed, st.MemTotal, 95)
	if st.Machine.Temp >= 85 {
		bad("temp", "resources", "The processor is very hot", "The processor has cooled down")
	}
	if _, err := lookProgram("smartctl"); err == nil {
		if time.Since(w.looked) >= time.Hour {
			w.looked, w.disks = time.Now(), nil
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			found := diag.Smart(ctx)
			s.noteDisks(found)
			for _, d := range found {
				if d.Health == "failing" || d.Health == "watch" {
					w.disks = append(w.disks, notify.Problem{Key: "disk:" + d.Name, Kind: "resources", Text: fmt.Sprintf("The drive %s shows signs of failing: replace it soon", d.Name), Level: notify.Danger})
				}
			}
		}
		problems = append(problems, w.disks...)
	}
	if a := c.ACME; a.Enabled && s.LetsEncrypt != nil {
		if st := s.LetsEncrypt.Status(a); st.Error != "" && time.Until(st.Expires) < 20*24*time.Hour {
			bad("certificate", "system", "The certificate of "+a.Domain+" could not be renewed: "+st.Error, "The certificate of "+a.Domain+" is fine again")
		}
	}
	if !w.started {
		events = append(events, notify.Event{Kind: "system", Text: "AiSense has started: the machine or the service was restarted", Level: notify.Info, Icon: "🔄"})
	}
	incidents := s.Eng.Audit().Incidents // newest first
	for k := len(incidents) - 1; k >= 0; k-- {
		if i := incidents[k]; i.Time.After(w.incident) {
			w.incident = i.Time
			if w.started {
				events = append(events, notify.Event{Kind: "system", Text: i.What + ": " + i.Detail})
			}
		}
	}
	if l, err := s.bans(); err == nil {
		now := map[string]bool{}
		var fresh []engine.Ban
		for _, b := range l {
			now[b.IP] = true
			if w.started && !w.bans[b.IP] && b.Reason != "Blocked by hand" {
				fresh = append(fresh, b)
			}
		}
		w.bans = now
		_, _, remind := c.Notify.Limits()
		for _, text := range w.attack.look(time.Now(), remind, fresh) {
			level := notify.Danger
			if strings.HasPrefix(text, "The attack is over") {
				level = notify.Good
			}
			events = append(events, notify.Event{Kind: "security", Text: text, Level: level})
		}
	}
	cut := s.Eng.CutOff()
	held := map[string]bool{}
	for _, x := range cut {
		key := x.MAC + x.Until.String()
		held[key] = true
		if w.started && !w.held[key] && x.Reason != "Cut off by hand" {
			events = append(events, notify.Event{Kind: "security", Text: fmt.Sprintf("The device %s was cut off the Internet for a while: %s", x.IP, x.Reason), Level: notify.Danger, Icon: "⛔"})
		}
	}
	w.held = held
	if s.Offbox != nil {
		st := s.Offbox.state()
		if live, _ := s.Eng.Live(); live.Offbox.Enabled && st.Error != "" {
			problems = append(problems, notify.Problem{Key: "offbox", Kind: "system", Text: "The backup could not be sent elsewhere: " + st.Error, Over: "Backups are being sent elsewhere again"})
		}
		if v := s.release(); v.Newer && v.Version != st.Told {
			events = append(events, notify.Event{Kind: "system", Text: fmt.Sprintf("AiSense %s is available: %s", v.Version, v.URL), Level: notify.Info, Icon: "🆕"})
			s.Offbox.set(func(st *offboxState) { st.Told = v.Version })
		}
	}
	if s.Activity != nil {
		l := s.Activity.Warnings()
		names := map[string]string{}
		for k := len(l) - 1; k >= 0; k-- {
			if x := l[k]; x.Time.After(w.warned) {
				w.warned = x.Time
				if w.started {
					if len(names) == 0 {
						names = s.machineNames()
					}
					events = append(events, notify.Event{Kind: "security", Text: x.Text(cmp.Or(names[x.MAC], x.MAC)), Icon: "📤"})
				}
			}
		}
	}
	w.started = true
	return problems, events
}

func (s *Server) bans() ([]engine.Ban, error) { return s.Eng.Bans() }

// Notifying reports what goes wrong until ctx ends.
func (s *Server) Notifying(ctx context.Context) {
	w := &watched{address: map[string]string{}, incident: time.Now()}
	// The network needs a moment after a start; its absence then is no news.
	wait := time.NewTimer(time.Minute)
	for {
		select {
		case <-ctx.Done():
			return
		case <-wait.C:
		}
		c := s.live()
		if len(notify.Channels(c.Notify)) == 0 {
			s.takeNews() // nobody to tell
			*w = watched{address: map[string]string{}, incident: time.Now(), started: w.started}
			w.started = true // switching it on later is not a restart
		} else {
			p, e := s.gather(w)
			e = append(e, s.takeNews()...)
			s.Reporter.Look(c.Notify, s.Eng.Time(), p, e)
			s.Reporter.Flush(ctx, c.Notify, c.Hostname)
		}
		wait.Reset(30 * time.Second)
	}
}

// testNotify sends a message with the saved settings, applied or not.
func (s *Server) testNotify(r *http.Request) (any, error) {
	c := s.Eng.Draft()
	channel := r.PathValue("channel")
	lang := c.Notify.Language
	if lang == "" {
		lang = "en"
	}
	enabled := false
	for _, x := range notify.Channels(c.Notify) {
		enabled = enabled || x == channel
	}
	if !enabled {
		return nil, errors.New("switch this channel on and save first")
	}
	said := i18n.In(lang, "This is a test. If you read it, notifications work.")
	return true, s.Reporter.Send(r.Context(), c.Notify, channel, "✅ AiSense "+c.Hostname+": "+said, "✅ "+said)
}

func (s *Server) notifyState(*http.Request) (any, error) {
	return s.Reporter.Failures(), nil
}
