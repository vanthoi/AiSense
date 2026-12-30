package web

import (
	"context"
	"os/exec"
	"strings"
	"time"

	"aisense/internal/engine"
	"aisense/internal/trace"
)

// Watchdog starts essential services again when they have stopped. systemd
// does this for AiSense's own services, but not for all others: dnsmasq, for
// one, stays down after a crash and takes DHCP and DNS with it.
type Watchdog struct {
	Eng   *engine.Engine
	State func(unit string) string
	Run   engine.Runner
	Pause time.Duration // before looking a second time

	told map[string]time.Time
}

func NewWatchdog(e *engine.Engine) *Watchdog {
	return &Watchdog{Eng: e, State: unitState, Run: engine.Exec, Pause: 2 * time.Second}
}

func unitState(unit string) string {
	b, _ := exec.Command("systemctl", "show", "-P", "ActiveState", unit).Output()
	return strings.TrimSpace(string(b))
}

func (w *Watchdog) Loop(ctx context.Context) {
	last := time.Now()
	for t := time.NewTicker(5 * time.Second); ; {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			c, _ := w.Eng.Live()
			if !c.Watchdog.Disabled && time.Since(last) >= c.Watchdog.Every() {
				w.Check()
				last = time.Now()
			}
		}
	}
}

func (w *Watchdog) Check() {
	down := func(unit string) bool { s := w.State(unit); return s == "inactive" || s == "failed" }
	c, _ := w.Eng.Live()
	seen := map[string]bool{}
	for _, x := range services {
		unit := x.Units[0]
		if seen[unit] {
			continue
		}
		seen[unit] = true
		if x.ID == "dhcp" {
			x.Name = "DHCP and DNS" // one program
		}
		if x.ID == "aisense" || x.ID == "ssh" || !x.Used(c) || !down(unit) {
			continue
		}
		// It may just be restarting because a change is being applied.
		if time.Sleep(w.Pause); !down(unit) {
			continue
		}
		w.Run("", "systemctl", "reset-failed", unit) // or systemd may refuse after many crashes
		err := w.Run("", "systemctl", "start", unit)
		// One that keeps crashing must not fill the list of incidents.
		if time.Since(w.told[x.ID]) < 10*time.Minute {
			trace.Warnf("service %s stopped again, started: %v", x.Name, err == nil)
			continue
		}
		if w.told == nil {
			w.told = map[string]time.Time{}
		}
		w.told[x.ID] = time.Now()
		if err != nil {
			w.Eng.Note("A service has stopped and does not start", x.Name+": "+err.Error(), err)
		} else {
			w.Eng.Note("A service had stopped and was started again", x.Name, nil)
		}
	}
	w.checkSSH()
}

// checkSSH holds SSH to what the SSH page says: off stays off, and on means
// that it answers, not only that systemd calls it active.
func (w *Watchdog) checkSSH() {
	wrong := w.Eng.SSHWrong()
	if wrong == "" {
		return
	}
	if time.Sleep(w.Pause); w.Eng.SSHWrong() != wrong {
		return
	}
	// Stopping it is repeated every time. Starting a server that does not answer
	// is not: the cause may be a setting of another program. Either is recorded
	// once in ten minutes.
	recent := time.Since(w.told["ssh "+wrong]) < 10*time.Minute
	if recent && wrong == "silent" {
		trace.Warnf("SSH does not answer again, left so for now")
		return
	}
	if w.told == nil {
		w.told = map[string]time.Time{}
	}
	err := w.Eng.FixSSH(wrong)
	if recent {
		trace.Warnf("SSH was running again although it is turned off, stopped: %v", err == nil)
		return
	}
	w.told["ssh "+wrong] = time.Now()
	what := "SSH did not answer and was started again"
	switch {
	case wrong == "running" && err == nil:
		what = "SSH was running although it is turned off, and was stopped"
	case wrong == "running":
		what = "SSH is running although it is turned off, and does not stop"
	case err != nil:
		what = "SSH does not answer and could not be started again"
	}
	detail := "SSH"
	if err != nil {
		detail = err.Error()
	}
	w.Eng.Note(what, detail, err)
}
