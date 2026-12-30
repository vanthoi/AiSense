// Package netlog collects the firewall log and keeps it in a file of its own.
package netlog

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"aisense/internal/compile"
	"aisense/internal/trace"
)

type Entry struct {
	Time    time.Time `json:"time"`
	Action  string    `json:"action"`
	Rule    string    `json:"rule"`
	In      string    `json:"in"`
	Out     string    `json:"out"`
	Src     string    `json:"src"`
	Dst     string    `json:"dst"`
	Proto   string    `json:"proto"`
	SrcPort int       `json:"src_port"`
	DstPort int       `json:"dst_port"`
	Flags   string    `json:"flags"`
}

// Parse decodes one kernel message; ok is false for unrelated lines.
func Parse(t time.Time, msg string) (e Entry, ok bool) {
	i := strings.Index(msg, compile.LogPrefix)
	if i < 0 {
		return e, false
	}
	parts := strings.SplitN(msg[i+len(compile.LogPrefix):], ":", 3)
	if len(parts) != 3 {
		return e, false
	}
	e = Entry{Time: t, Action: parts[0], Rule: parts[1]}
	var flags []string
	for _, f := range strings.Fields(parts[2]) {
		k, v, kv := strings.Cut(f, "=")
		if !kv {
			switch f {
			case "SYN", "ACK", "FIN", "RST":
				flags = append(flags, f)
			}
			continue
		}
		switch k {
		case "IN":
			e.In = v
		case "OUT":
			e.Out = v
		case "SRC", "DST", "PROTO", "SPT", "DPT":
			// ICMP errors embed the original packet; keep the outer header.
			switch {
			case k == "SRC" && e.Src == "":
				e.Src = v
			case k == "DST" && e.Dst == "":
				e.Dst = v
			case k == "PROTO" && e.Proto == "":
				e.Proto = strings.ToLower(v)
			case k == "SPT" && e.SrcPort == 0:
				e.SrcPort, _ = strconv.Atoi(v)
			case k == "DPT" && e.DstPort == 0:
				e.DstPort, _ = strconv.Atoi(v)
			}
		}
	}
	e.Flags = strings.Join(flags, ",")
	return e, e.Src != ""
}

const capacity = 20000

type Store struct {
	mu   sync.RWMutex
	buf  []Entry
	next int
	err  string
	// Log is where the lines are kept, nil keeps none.
	Log *File

	listeners map[int]chan Line
	lastID    int
}

func (s *Store) Add(e Entry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.buf) < capacity {
		s.buf = append(s.buf, e)
		return
	}
	s.buf[s.next] = e
	s.next = (s.next + 1) % capacity
}

// Clear forgets what was collected.
func (s *Store) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.buf, s.next = nil, 0
	if s.Log != nil {
		s.Log.Clear()
	}
}

// Listen returns the lines as they come, until stop is called. A listener that
// does not keep up misses lines.
func (s *Store) Listen() (<-chan Line, func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.listeners == nil {
		s.listeners = map[int]chan Line{}
	}
	s.lastID++
	id, c := s.lastID, make(chan Line, 1000)
	s.listeners[id] = c
	return c, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if _, ok := s.listeners[id]; ok {
			delete(s.listeners, id)
			close(c)
		}
	}
}

// take records a new line.
func (s *Store) take(t time.Time, msg string) {
	e, ok := Parse(t, msg)
	if !ok {
		return
	}
	s.Add(e)
	if s.Log != nil {
		s.Log.Add(t, msg)
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, c := range s.listeners {
		select {
		case c <- Line{t, msg}:
		default:
		}
	}
}

// Err reports why collection is not working, or "".
func (s *Store) Err() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.err
}

type Filter struct {
	Action, Src, Dst, Proto, In string
	DstPort                     int
	Since                       time.Time
	Limit                       int
}

func (f Filter) match(e *Entry) bool {
	return (f.Action == "" || f.Action == e.Action) && (f.Src == "" || f.Src == e.Src) &&
		(f.Dst == "" || f.Dst == e.Dst) && (f.Proto == "" || f.Proto == e.Proto) &&
		(f.In == "" || f.In == e.In) && (f.DstPort == 0 || f.DstPort == e.DstPort) &&
		!e.Time.Before(f.Since)
}

// Query returns matching entries newest first, plus the total match count.
func (s *Store) Query(f Filter) (out []Entry, total int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out = []Entry{}
	for i := len(s.buf) - 1; i >= 0; i-- {
		e := &s.buf[(s.next+i)%len(s.buf)]
		if f.match(e) {
			if total++; total <= f.Limit {
				out = append(out, *e)
			}
		}
	}
	return
}

type Count struct {
	Key   string `json:"key"`
	Count int    `json:"count"`
}

type Summary struct {
	Total      int       `json:"total"`
	Oldest     time.Time `json:"oldest"`
	ByAction   []Count   `json:"by_action"`
	TopSources []Count   `json:"top_blocked_sources"`
	TopPorts   []Count   `json:"top_blocked_ports"`
	Scanners   []Count   `json:"possible_port_scanners"` // key=source, count=distinct ports
}

func (s *Store) Summarize(since time.Time) Summary {
	s.mu.RLock()
	defer s.mu.RUnlock()
	act, src, port := map[string]int{}, map[string]int{}, map[string]int{}
	spread := map[string]map[int]bool{}
	var sum Summary
	for i := range s.buf {
		e := &s.buf[(s.next+i)%len(s.buf)]
		if e.Time.Before(since) {
			continue
		}
		if sum.Total == 0 {
			sum.Oldest = e.Time
		}
		sum.Total++
		act[e.Action]++
		if e.Action == "pass" {
			continue
		}
		src[e.Src]++
		if e.DstPort > 0 {
			port[e.Proto+"/"+strconv.Itoa(e.DstPort)]++
			if spread[e.Src] == nil {
				spread[e.Src] = map[int]bool{}
			}
			spread[e.Src][e.DstPort] = true
		}
	}
	scan := map[string]int{}
	for k, v := range spread {
		if len(v) >= 10 {
			scan[k] = len(v)
		}
	}
	sum.ByAction, sum.TopSources, sum.TopPorts, sum.Scanners = top(act), top(src), top(port), top(scan)
	return sum
}

func top(m map[string]int) []Count {
	out := make([]Count, 0, len(m))
	for k, v := range m {
		out = append(out, Count{k, v})
	}
	sort.Slice(out, func(a, b int) bool {
		if out[a].Count != out[b].Count {
			return out[a].Count > out[b].Count
		}
		return out[a].Key < out[b].Key
	})
	return out[:min(len(out), 10)]
}

// Follow collects what the rules log until ctx ends, after reading back what
// was kept from before.
func (s *Store) Follow(ctx context.Context) {
	s.restore(ctx)
	if s.Log != nil {
		go func() {
			// Looked at every second, so that a changed setting counts at once.
			tick := time.NewTicker(time.Second)
			defer tick.Stop()
			last := time.Now()
			for {
				select {
				case <-ctx.Done():
					s.Log.Flush()
					return
				case now := <-tick.C:
					if now.Sub(last) >= s.Log.every() {
						s.Log.Flush()
						last = now
					}
				}
			}
		}()
	}
	for ctx.Err() == nil {
		s.setErr("")
		err := listen(ctx, func(msg string) { s.take(time.Now(), msg) })
		if ctx.Err() == nil {
			msg := "the firewall log cannot be read"
			if err != nil {
				msg += ": " + err.Error()
			}
			trace.Warnf("%s, trying again", msg)
			s.setErr(msg)
		}
		select {
		case <-ctx.Done():
		case <-time.After(3 * time.Second):
		}
	}
	if s.Log != nil {
		s.Log.Flush()
	}
}

// restore fills the memory from the file, or once, after the update to this way
// of keeping it, from the kernel journal where the lines went before.
func (s *Store) restore(ctx context.Context) {
	if s.Log == nil {
		return
	}
	lines := s.Log.Last(capacity)
	if len(lines) == 0 {
		lines = journalLines(ctx)
		for _, l := range lines {
			s.Log.Add(l.Time, l.Msg)
		}
		s.Log.Flush()
	}
	for _, l := range lines {
		if e, ok := Parse(l.Time, l.Msg); ok {
			s.Add(e)
		}
	}
}

func journalLines(ctx context.Context) (out []Line) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "journalctl", "-k", "-o", "json", "-n", strconv.Itoa(capacity), "-g", compile.LogPrefix)
	b, err := cmd.Output()
	if err != nil {
		return nil // none, or no journal here
	}
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var j struct {
			Time string `json:"__REALTIME_TIMESTAMP"`
			Msg  any    `json:"MESSAGE"`
		}
		if json.Unmarshal(sc.Bytes(), &j) != nil {
			continue
		}
		msg, _ := j.Msg.(string)
		us, _ := strconv.ParseInt(j.Time, 10, 64)
		out = append(out, Line{time.UnixMicro(us), msg})
	}
	return out
}

func (s *Store) setErr(e string) {
	s.mu.Lock()
	s.err = e
	s.mu.Unlock()
}
