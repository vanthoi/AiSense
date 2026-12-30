package notify

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"aisense/internal/config"
	"aisense/internal/i18n"
	"aisense/internal/trace"
)

// Problem is something that is wrong now. It is reported when it starts and
// when it is over.
type Problem struct {
	Key, Kind, Text string
	Over            string // what to say when it is gone; "" says nothing
}

// Event is something that happened once.
type Event struct{ Kind, Text string }

type line struct {
	at         time.Time
	kind, text string
}

type pending struct {
	Problem
	seen, gone int
	told       bool
}

const (
	settle = 2   // looks in a row before a change counts: a restart is no news
	most   = 100 // lines kept while nothing can be sent
)

// Reporter collects what is new and sends it in one message.
type Reporter struct {
	mu    sync.Mutex
	open  map[string]*pending
	queue map[string][]line // by channel, not yet delivered
	// Send is replaced by tests.
	Send func(ctx context.Context, n config.Notify, channel, subject, text string) error
	// Last is the latest failure of each channel, "" when it works.
	last map[string]string
	sent map[string][]time.Time // of the last 24 hours, by channel
	Now  func() time.Time
}

func NewReporter() *Reporter {
	return &Reporter{open: map[string]*pending{}, queue: map[string][]line{}, last: map[string]string{}, sent: map[string][]time.Time{}, Send: Send, Now: time.Now}
}

// Failures says which channels did not deliver last time, and why.
func (r *Reporter) Failures() map[string]string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := map[string]string{}
	for k, v := range r.last {
		if v != "" {
			out[k] = v
		}
	}
	return out
}

// Look takes the problems there are now and what has happened since the last look.
func (r *Reporter) Look(n config.Notify, now time.Time, problems []Problem, events []Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var fresh []line
	say := func(kind, text string) {
		if !slices.Contains(n.Off, kind) {
			fresh = append(fresh, line{now, kind, text})
		}
	}
	there := map[string]bool{}
	for _, p := range problems {
		there[p.Key] = true
		o := r.open[p.Key]
		if o == nil {
			o = &pending{}
			r.open[p.Key] = o
		}
		o.Problem, o.gone = p, 0
		if o.seen++; o.seen == settle && !o.told {
			o.told = true
			say(p.Kind, p.Text)
		}
	}
	for k, o := range r.open {
		if there[k] {
			continue
		}
		if o.gone++; o.gone >= settle {
			if o.told && o.Over != "" {
				say(o.Kind, o.Over)
			}
			delete(r.open, k)
		} else if !o.told {
			o.seen = 0
		}
	}
	for _, e := range events {
		say(e.Kind, e.Text)
	}
	for _, ch := range Channels(n) {
		q := append(r.queue[ch], fresh...)
		if len(q) > most {
			q = q[len(q)-most:]
		}
		r.queue[ch] = q
	}
	for ch := range r.queue {
		if !slices.Contains(Channels(n), ch) {
			delete(r.queue, ch)
			delete(r.last, ch)
		}
	}
}

// mustWait keeps to the limits of the owner. What waits is not lost: it goes
// with the next message.
func (r *Reporter) mustWait(n config.Notify, ch string) bool {
	gap, perDay, _ := n.Limits()
	now := r.Now()
	l := slices.DeleteFunc(r.sent[ch], func(t time.Time) bool { return now.Sub(t) >= 24*time.Hour })
	r.sent[ch] = l
	return len(l) > 0 && now.Sub(l[len(l)-1]) < gap || perDay > 0 && len(l) >= perDay
}

// Flush sends what waits. What cannot be sent stays for the next time: the
// Internet may be what is down.
func (r *Reporter) Flush(ctx context.Context, n config.Notify, host string) {
	for _, ch := range Channels(n) {
		r.mu.Lock()
		q := slices.Clone(r.queue[ch])
		wait := r.mustWait(n, ch)
		r.mu.Unlock()
		if len(q) == 0 || wait {
			continue
		}
		lang := n.Language
		if lang == "" {
			lang = "en"
		}
		var b strings.Builder
		for _, l := range q {
			b.WriteString(l.at.Format("2006-01-02 15:04:05") + "  " + i18n.In(lang, l.text) + "\n")
		}
		subject := "AiSense " + host + ": " + i18n.In(lang, q[len(q)-1].text)
		err := r.Send(ctx, n, ch, clip(subject, 150), strings.TrimSpace(b.String()))
		r.mu.Lock()
		if err != nil {
			if r.last[ch] != err.Error() {
				trace.Warnf("notification by %s: %v", ch, err)
			}
			r.last[ch] = err.Error()
		} else {
			r.last[ch] = ""
			r.sent[ch] = append(r.sent[ch], r.Now())
			r.queue[ch] = r.queue[ch][min(len(q), len(r.queue[ch])):]
		}
		r.mu.Unlock()
	}
}
