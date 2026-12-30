// Package cron runs the scheduled tasks of the configuration.
package cron

import (
	"context"
	"os/exec"
	"strings"
	"sync"
	"time"

	"aisense/internal/config"
	"aisense/internal/trace"
)

// Run is what happened the last time a task ran.
type Run struct {
	Start   int64  `json:"start"` // Unix seconds
	Seconds int    `json:"seconds"`
	Running bool   `json:"running,omitempty"`
	OK      bool   `json:"ok"`
	Output  string `json:"output,omitempty"` // the last of what it printed
}

const keep = 2000 // bytes of output

type Runner struct {
	mu   sync.Mutex
	runs map[string]Run
	// Exec runs a command; tests replace it.
	Exec func(ctx context.Context, id, command string) ([]byte, error)
}

func New() *Runner {
	return &Runner{runs: map[string]Run{}, Exec: func(ctx context.Context, id, command string) ([]byte, error) {
		// Outside the sandbox of AiSense. A task still running keeps its name,
		// so it is not started twice.
		return exec.CommandContext(ctx, "systemd-run", "--quiet", "--wait", "--collect", "--pipe", "--expand-environment=no",
			"--unit=aisense-cron-"+id, "--property=RuntimeMaxSec=3600", "/bin/sh", "-c", command).CombinedOutput()
	}}
}

// Start runs a task in the background, unless it is running.
func (r *Runner) Start(ctx context.Context, j config.CronJob) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.runs[j.ID].Running {
		return false
	}
	start := time.Now()
	r.runs[j.ID] = Run{Start: start.Unix(), Running: true}
	go func() {
		out, err := r.Exec(ctx, j.ID, j.Command)
		if len(out) > keep {
			out = out[len(out)-keep:]
		}
		text := strings.ToValidUTF8(string(out), "")
		if err != nil {
			text = strings.TrimSpace(text + "\n" + err.Error())
			trace.Warnf("scheduled task %q failed: %v", j.Name, err)
		}
		r.mu.Lock()
		defer r.mu.Unlock()
		r.runs[j.ID] = Run{Start: start.Unix(), Seconds: int(time.Since(start).Seconds()), OK: err == nil, Output: text}
	}()
	return true
}

func (r *Runner) Runs() map[string]Run {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := map[string]Run{}
	for k, v := range r.runs {
		out[k] = v
	}
	return out
}

// Due starts the tasks of this minute.
func (r *Runner) Due(ctx context.Context, jobs []config.CronJob, now time.Time) {
	for _, j := range jobs {
		if t, err := config.ParseTimes(j.When); err == nil && !j.Disabled && t.Match(now) {
			r.Start(ctx, j)
		}
	}
}

// Loop looks once in every minute. now gives the time of the zone in use.
func (r *Runner) Loop(ctx context.Context, live func() *config.Config, now func() time.Time) {
	var last int64
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			n := now()
			// A clock that jumps does not run what lies between.
			if m := n.Unix() / 60; m != last {
				if last != 0 {
					r.Due(ctx, live().Cron, n)
				}
				last = m
			}
		}
	}
}
