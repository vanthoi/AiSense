package pppoe

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"reflect"
	"strconv"

	"aisense/internal/trace"
)

// logf writes to the log and says which connection it is about, except for the
// first one, which is the only one nearly everywhere.
func (c Config) logf(f string, a ...any) {
	log.Printf(c.tag()+f, a...)
}

func (c Config) warnf(f string, a ...any) { trace.Warnf(c.tag()+f, a...) }

// detail is for following a connection step by step.
func (c Config) detail(f string, a ...any) { trace.Detail(c.tag()+f, a...) }

func (c Config) tag() string {
	if c.Name != "pppoe0" && c.Name != "" {
		return "[" + c.Name + "] "
	}
	return ""
}

// route is the default route through the connection. It is "static" because
// systemd-networkd removes others when it reloads.
func (c Config) route() []string {
	r := []string{"route", "replace", "default", "dev", c.Name, "proto", "static"}
	if c.Metric != 0 {
		r = append(r, "metric", strconv.Itoa(c.Metric))
	}
	return r
}

// Parse reads one connection or a list of them.
func Parse(b []byte) ([]Config, error) {
	var l []Config
	if bytes.HasPrefix(bytes.TrimSpace(b), []byte("[")) {
		err := json.Unmarshal(b, &l)
		return l, err
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, err
	}
	return []Config{c}, nil
}

// RunAll keeps several connections up. After each reload it starts, stops or
// restarts those whose settings changed and leaves the others alone.
func RunAll(ctx context.Context, load func() ([]Config, error), reload <-chan struct{}) error {
	return runAll(ctx, load, reload, Run)
}

func runAll(ctx context.Context, load func() ([]Config, error), reload <-chan struct{}, run func(context.Context, Config)) error {
	type job struct {
		cfg  Config
		stop func()
	}
	jobs := map[string]job{}
	defer func() {
		// All are told first, so that each has the time to say goodbye.
		for _, j := range jobs {
			go j.stop()
		}
		for _, j := range jobs {
			j.stop()
		}
	}()
	l, err := load()
	if err != nil {
		return err
	}
	for {
		want := map[string]Config{}
		for _, c := range l {
			want[c.Name] = c
		}
		for n, j := range jobs {
			if c, ok := want[n]; !ok || !reflect.DeepEqual(c, j.cfg) {
				j.stop()
				delete(jobs, n)
			}
		}
		for n, c := range want {
			if _, ok := jobs[n]; ok {
				continue
			}
			sub, cancel := context.WithCancel(ctx)
			done := make(chan struct{})
			go func() { defer close(done); run(sub, c) }()
			jobs[n] = job{c, func() { cancel(); <-done }}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-reload:
			n, err := load()
			if err != nil { // keep what works
				trace.Errorf("PPPoE: the settings cannot be read: %v", err)
				continue
			}
			l = n
		}
	}
}
