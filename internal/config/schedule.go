package config

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Schedule is a time of the week during which the rules that name it count.
type Schedule struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Days []int  `json:"days"` // 0 is Sunday
	From string `json:"from"` // "HH:MM"; To before From runs past midnight
	To   string `json:"to"`
}

var reSchedule = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

// Active reports whether t, in the zone it carries, falls in the schedule.
func (s Schedule) Active(t time.Time) bool {
	now, today := t.Format("15:04"), int(t.Weekday())
	on := func(day int) bool { return slices.Contains(s.Days, day) }
	switch {
	case s.From == s.To: // the whole day
		return on(today)
	case s.From < s.To:
		return on(today) && now >= s.From && now < s.To
	}
	// Past midnight: the end belongs to the day on which it began.
	return on(today) && now >= s.From || on((today+6)%7) && now < s.To
}

func (c *Config) Schedule(id string) *Schedule {
	for i := range c.Schedules {
		if c.Schedules[i].ID == id {
			return &c.Schedules[i]
		}
	}
	return nil
}

// At is the configuration as it counts at t: rules outside their schedule are off.
func (c *Config) At(t time.Time) *Config {
	if len(c.Schedules) == 0 {
		return c
	}
	n := c.Clone()
	for i := range n.Rules {
		if s := n.Schedule(n.Rules[i].Schedule); s != nil && !s.Active(t) {
			n.Rules[i].Enabled = false
		}
	}
	return n
}

func (c *Config) validateSchedules() error {
	seen := map[string]bool{}
	for _, s := range c.Schedules {
		if !reDDNSID.MatchString(s.ID) || seen[s.ID] {
			return fmt.Errorf("schedules: bad or double entry %q", s.ID)
		}
		seen[s.ID] = true
		if strings.TrimSpace(s.Name) == "" || len(s.Name) > 100 || strings.ContainsAny(s.Name, "\r\n") {
			return fmt.Errorf("every schedule needs a name")
		}
		if len(s.Days) == 0 || slices.ContainsFunc(s.Days, func(d int) bool { return d < 0 || d > 6 }) {
			return fmt.Errorf("schedule %s: choose at least one day", s.Name)
		}
		if !reSchedule.MatchString(s.From) || !reSchedule.MatchString(s.To) {
			return fmt.Errorf("schedule %s: write times as 21:30", s.Name)
		}
	}
	for _, r := range c.Rules {
		if r.Schedule != "" && !seen[r.Schedule] {
			return fmt.Errorf("a rule names a schedule that does not exist: %s", r.Description)
		}
	}
	return nil
}
