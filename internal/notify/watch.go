package notify

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"aisense/internal/config"
	"aisense/internal/i18n"
	"aisense/internal/trace"
)

// Level says how much a message asks for: its first line shows the worst.
type Level int

const (
	Warn   Level = iota // look at it when there is time; the usual one
	Info                // only so that you know
	Good                // something is right again
	Danger              // go and look now
)

// A picture says what a line is about before it is read.
var (
	heads  = map[Level]string{Danger: "🚨", Warn: "⚠️", Info: "ℹ️", Good: "✅"}
	weight = map[Level]int{Good: 0, Info: 1, Warn: 2, Danger: 3}
	icons  = map[string]string{"internet": "🌐", "services": "⚙️", "resources": "💾", "security": "🛡️", "devices": "🕵️", "system": "🔧", "power": "⚡"}
)

// picture of a line; one that is urgent says so in front of it, for in a chat
// no first line does.
func (l line) picture() string {
	if l.level == Danger {
		l.level = Warn
		return "🚨" + l.picture()
	}
	switch {
	case l.level == Good:
		return "✅"
	case l.icon != "":
		return l.icon
	case icons[l.kind] != "":
		return icons[l.kind]
	}
	return "🔔"
}

// Problem is something that is wrong now. It is reported when it starts and
// when it is over.
type Problem struct {
	Key, Kind, Text string
	Over            string // what to say when it is gone; "" says nothing
	Level           Level
	Icon            string // "" is the one of the kind
}

// Event is something that happened once.
type Event struct {
	Kind, Text string
	Level      Level
	Icon       string
}

type line struct {
	at         time.Time
	kind, text string
	level      Level
	icon       string
}

type pending struct {
	Problem
	seen, gone int
	told       bool
}

const (
	settle = 2    // looks in a row before a change counts: a restart is no news
	most   = 100  // lines kept while nothing can be sent
	chat   = 1800 // letters of one chat message; Discord takes 2000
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
	say := func(kind, text string, level Level, icon string) {
		if !slices.Contains(n.Off, kind) {
			fresh = append(fresh, line{now, kind, text, level, icon})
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
			say(p.Kind, p.Text, p.Level, p.Icon)
		}
	}
	for k, o := range r.open {
		if there[k] {
			continue
		}
		if o.gone++; o.gone >= settle {
			if o.told && o.Over != "" {
				say(o.Kind, o.Over, Good, o.Icon)
			}
			delete(r.open, k)
		} else if !o.told {
			o.seen = 0
		}
	}
	for _, e := range events {
		say(e.Kind, e.Text, e.Level, e.Icon)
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
		for k, l := range q {
			// The day only when it is not today: the line waited for the line to
			// come back.
			at := l.at.Format("15:04")
			if now := r.Now(); l.at.Format(time.DateOnly) != now.Format(time.DateOnly) {
				at = l.at.Format("02/01 15:04")
			}
			one := l.picture() + " " + i18n.In(lang, l.text) + " · " + at + "\n\n"
			// A chat message holds only so much: the rest goes with the next
			// one, rather than being cut off or refused for good.
			if ch != "email" && k > 0 && utf8.RuneCountInString(b.String()+one) > chat {
				q = q[:k]
				break
			}
			b.WriteString(one)
		}
		worst := q[len(q)-1] // the subject is the latest of the most serious
		for _, l := range slices.Backward(q) {
			if weight[l.level] > weight[worst.level] {
				worst = l
			}
		}
		subject := heads[worst.level] + " AiSense " + host + ": " + i18n.In(lang, worst.text)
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
