package config

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// CronJob is a command run at set times, as root.
type CronJob struct {
	ID       string `json:"id"`
	Disabled bool   `json:"disabled,omitempty"`
	Name     string `json:"name,omitempty"`
	When     string `json:"when"` // minute hour day month weekday, as in crontab
	Command  string `json:"command"`
}

// Times says at which minutes a job runs.
type Times struct {
	minute, hour, day, month, weekday uint64 // one bit for each value
	anyDay, anyWeekday                bool
}

func cronField(s string, low, high int) (bits uint64, err error) {
	bad := fmt.Errorf("%q is not between %d and %d", s, low, high)
	for _, part := range strings.Split(s, ",") {
		r, every, stepped := strings.Cut(part, "/")
		step := 1
		if stepped {
			if step, err = strconv.Atoi(every); err != nil || step < 1 {
				return 0, bad
			}
		}
		from, to := low, high
		if r != "*" {
			a, b, two := strings.Cut(r, "-")
			if from, err = strconv.Atoi(a); err != nil {
				return 0, bad
			}
			to = from
			if two {
				if to, err = strconv.Atoi(b); err != nil {
					return 0, bad
				}
			} else if stepped {
				to = high
			}
		}
		if from < low || to > high || from > to {
			return 0, bad
		}
		for v := from; v <= to; v += step {
			bits |= 1 << v
		}
	}
	return bits, nil
}

// ParseTimes reads "minute hour day month weekday", or @hourly, @daily,
// @weekly and @monthly.
func ParseTimes(s string) (Times, error) {
	if long, ok := map[string]string{"@hourly": "0 * * * *", "@daily": "0 0 * * *", "@weekly": "0 0 * * 0", "@monthly": "0 0 1 * *"}[s]; ok {
		s = long
	}
	f := strings.Fields(s)
	if len(f) != 5 {
		return Times{}, fmt.Errorf("%q does not have the five parts minute, hour, day, month, weekday", s)
	}
	t := Times{anyDay: strings.HasPrefix(f[2], "*"), anyWeekday: strings.HasPrefix(f[4], "*")}
	for k, into := range []*uint64{&t.minute, &t.hour, &t.day, &t.month, &t.weekday} {
		bits, err := cronField(f[k], []int{0, 0, 1, 1, 0}[k], []int{59, 23, 31, 12, 7}[k])
		if err != nil {
			return Times{}, err
		}
		*into = bits
	}
	t.weekday |= t.weekday >> 7 & 1 // 7 is Sunday too
	return t, nil
}

// Match says whether a job runs in this minute. As in cron, when both the day
// and the weekday are restricted, either is enough.
func (t Times) Match(now time.Time) bool {
	has := func(bits uint64, v int) bool { return bits>>v&1 == 1 }
	day, weekday := has(t.day, now.Day()), has(t.weekday, int(now.Weekday()))
	ok := day && weekday
	if !t.anyDay && !t.anyWeekday {
		ok = day || weekday
	}
	return ok && has(t.minute, now.Minute()) && has(t.hour, now.Hour()) && has(t.month, int(now.Month()))
}

func (c *Config) validateCron() error {
	if len(c.Cron) > 50 {
		return fmt.Errorf("scheduled tasks: at most 50")
	}
	seen := map[string]bool{}
	for _, j := range c.Cron {
		name := j.Name
		if name == "" {
			name = j.ID
		}
		if !reIfaceID.MatchString(j.ID) || seen[j.ID] {
			return fmt.Errorf("scheduled task %s: bad or repeated ID", name)
		}
		seen[j.ID] = true
		if _, err := ParseTimes(j.When); err != nil {
			return fmt.Errorf("scheduled task %s: %w", name, err)
		}
		if strings.TrimSpace(j.Command) == "" || len(j.Command) > 1000 || strings.ContainsAny(j.Command, "\r\n\x00") || len(j.Name) > 100 {
			return fmt.Errorf("scheduled task %s: enter a command of one line", name)
		}
	}
	return nil
}
