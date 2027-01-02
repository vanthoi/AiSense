package config

import (
	"fmt"
	"net/mail"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"aisense/internal/secret"
)

// Notify says where to report what goes wrong.
type Notify struct {
	Email    Email    `json:"email,omitzero"`
	Telegram Telegram `json:"telegram,omitzero"`
	Webhook  Webhook  `json:"webhook,omitzero"`
	Language string   `json:"language,omitempty"` // of the messages; "" is English
	Off      []string `json:"off,omitempty"`      // kinds not to report

	// How often: 0 is the usual value below, -1 no limit.
	Gap    int `json:"gap_minutes,omitempty"`    // at least between two messages
	PerDay int `json:"per_day,omitempty"`        // messages in 24 hours
	Remind int `json:"remind_minutes,omitempty"` // while an attack goes on; -1: only when it starts and ends
}

// Limits are the three settings with their usual values put in; 0 is none.
func (n Notify) Limits() (gap time.Duration, perDay int, remind time.Duration) {
	or := func(v, usual int) int {
		if v == 0 {
			return usual
		}
		return max(v, 0)
	}
	return time.Duration(or(n.Gap, 5)) * time.Minute, or(n.PerDay, 24), time.Duration(or(n.Remind, 60)) * time.Minute
}

type Email struct {
	Enabled  bool     `json:"enabled,omitempty"`
	Host     string   `json:"host,omitempty"`
	Port     int      `json:"port,omitempty"`     // 0 is 587, or 465 with tls
	Security string   `json:"security,omitempty"` // starttls (default) | tls | none
	User     string   `json:"user,omitempty"`
	Password string   `json:"password,omitempty"` // encrypted on disk
	From     string   `json:"from,omitempty"`     // "" is the user
	To       []string `json:"to,omitempty"`
}

type Telegram struct {
	Enabled bool   `json:"enabled,omitempty"`
	Token   string `json:"token,omitempty"` // of the bot; encrypted on disk
	Chat    string `json:"chat,omitempty"`
}

// Webhook gets a POST with {"text": ..., "content": ...}, which Slack, Discord
// and many others understand.
type Webhook struct {
	Enabled bool   `json:"enabled,omitempty"`
	URL     string `json:"url,omitempty"` // holds a secret; encrypted on disk
}

// NotifyKinds are what can be reported.
var NotifyKinds = []string{"internet", "services", "resources", "security", "devices", "system", "power"}

const notifyPurpose = "notifications"

var (
	reToken = regexp.MustCompile(`^[0-9]{3,20}:[A-Za-z0-9_-]{20,100}$`)
	reChat  = regexp.MustCompile(`^(-?[0-9]{1,20}|@[A-Za-z0-9_]{3,64})$`)
)

func (e Email) Sender() string {
	if e.From != "" {
		return e.From
	}
	return e.User
}

func (c *Config) validateNotify() error {
	n := c.Notify
	if n.Gap < -1 || n.Gap > 1440 || n.PerDay < -1 || n.PerDay > 1000 || n.Remind < -1 || n.Remind > 10080 {
		return fmt.Errorf("notifications: a limit is out of range")
	}
	for _, k := range n.Off {
		if !slices.Contains(NotifyKinds, k) {
			return fmt.Errorf("notifications: unknown kind %q", k)
		}
	}
	if n.Language != "" && !slices.Contains([]string{"en", "vi"}, n.Language) {
		return fmt.Errorf("notifications: unknown language %q", n.Language)
	}
	if e := n.Email; e.Enabled {
		if Domain(e.Host) == "" && !isIP(e.Host) {
			return fmt.Errorf("e-mail: enter the name of the mail server")
		}
		if e.Port < 0 || e.Port > 65535 || !slices.Contains([]string{"", "starttls", "tls", "none"}, e.Security) {
			return fmt.Errorf("e-mail: the port or the encryption is not usable")
		}
		if len(e.To) == 0 || len(e.To) > 10 {
			return fmt.Errorf("e-mail: enter one to ten addresses to send to")
		}
		for _, a := range append([]string{e.Sender()}, e.To...) {
			if m, err := mail.ParseAddress(a); err != nil || m.Address != a {
				return fmt.Errorf("e-mail: %q is not an address like name@example.com", a)
			}
		}
		if len(e.User) > 200 || len(e.Password) > 500 || strings.ContainsAny(e.User+e.Password, "\r\n") {
			return fmt.Errorf("e-mail: the user name or password is not usable")
		}
	}
	if t := n.Telegram; t.Enabled {
		if t.Token == "" || !secret.Sealed(t.Token) && !reToken.MatchString(t.Token) {
			return fmt.Errorf("Telegram: enter the token of your bot, as BotFather gave it")
		}
		if !reChat.MatchString(t.Chat) {
			return fmt.Errorf("Telegram: enter the chat ID, a number, or @name of a channel")
		}
	}
	if w := n.Webhook; w.Enabled && !secret.Sealed(w.URL) {
		if u, err := url.Parse(w.URL); err != nil || u.Scheme != "https" && u.Scheme != "http" || u.Host == "" || len(w.URL) > 1000 {
			return fmt.Errorf("webhook: enter an http or https address")
		}
	}
	return nil
}

func (n *Notify) secrets() []*string {
	return []*string{&n.Email.Password, &n.Telegram.Token, &n.Webhook.URL}
}

// NotifySecrets names the saved secrets, for the page.
func (c *Config) NotifySecrets() (l []string) {
	for i, s := range c.Notify.secrets() {
		if *s != "" {
			l = append(l, []string{"notify:email", "notify:telegram", "notify:webhook"}[i])
		}
	}
	return l
}

// KeepNotifySecrets takes over secrets left blank from old. The password of one
// mail server is not sent to another.
func (c *Config) KeepNotifySecrets(old *Config) {
	o := old.Notify
	if e := &c.Notify.Email; e.Password == "" && e.Host == o.Email.Host && e.User == o.Email.User && e.User != "" {
		e.Password = o.Email.Password
	}
	if t := &c.Notify.Telegram; t.Token == "" {
		t.Token = o.Telegram.Token
	}
	if w := &c.Notify.Webhook; w.URL == "" {
		w.URL = o.Webhook.URL
	}
}

// HideNotifySecrets blanks them before the settings go to the page.
func (c *Config) HideNotifySecrets() {
	for _, s := range c.Notify.secrets() {
		*s = ""
	}
}

func isIP(s string) bool {
	_, err := netip.ParseAddr(s)
	return err == nil
}
