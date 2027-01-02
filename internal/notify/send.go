// Package notify tells the admin by e-mail, Telegram or webhook what goes wrong.
package notify

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"net/smtp"
	"net/textproto"
	"net/url"
	"strconv"
	"strings"
	"time"

	"aisense/internal/config"
)

const limit = 20 * time.Second

// TelegramAPI is replaced by tests.
var TelegramAPI = "https://api.telegram.org"

// Channels names those switched on.
func Channels(n config.Notify) (l []string) {
	if n.Email.Enabled {
		l = append(l, "email")
	}
	if n.Telegram.Enabled {
		l = append(l, "telegram")
	}
	if n.Webhook.Enabled {
		l = append(l, "webhook")
	}
	return l
}

// Send delivers one message over one channel. Errors never hold a secret.
func Send(ctx context.Context, n config.Notify, channel, subject, text string) error {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	// A mail shows its subject apart from the text; in a chat the two stand
	// together, and the event that is also in the list would be read twice.
	head := subject
	if h, last, ok := strings.Cut(subject, ": "); ok && strings.Contains(text, strings.TrimSuffix(last, "…")) {
		// The chat shows who sends already. Only a firewall with a name of
		// its own still says which one it is.
		head = strings.Replace(h, "AiSense ", "", 1)
		if strings.HasSuffix(strings.ToLower(h), " aisense") {
			head = ""
		}
	}
	switch channel {
	case "email":
		return mail(ctx, n.Email, subject, text)
	case "telegram":
		return post(ctx, TelegramAPI+"/bot"+n.Telegram.Token+"/sendMessage", map[string]any{"chat_id": n.Telegram.Chat, "text": strings.TrimSpace(head + "\n\n" + text), "disable_web_page_preview": true})
	case "webhook":
		all := strings.TrimSpace(head + "\n\n" + text)
		// Discord shows "content" right under the name of the sender and drops
		// blank lines in front of it: a character without width keeps one.
		return post(ctx, n.Webhook.URL, map[string]any{"text": all, "content": "\u200b\n" + clip(all, 1900), "title": head, "message": text})
	}
	return errors.New("there is no such channel")
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}

func post(ctx context.Context, to string, body any) error {
	b, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, "POST", to, bytes.NewReader(b))
	if err != nil {
		return errors.New("the address cannot be used")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "AiSense")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		// The address holds the secret: only what went wrong is passed on.
		var u *url.Error
		if errors.As(err, &u) {
			err = u.Err
		}
		return fmt.Errorf("the message cannot be sent: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		why, _ := io.ReadAll(io.LimitReader(res.Body, 200))
		return fmt.Errorf("the server refused the message: %s %s", res.Status, strings.TrimSpace(string(why)))
	}
	return nil
}

func message(from string, to []string, subject, text string, now time.Time) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: base64\r\nAuto-Submitted: auto-generated\r\n\r\n",
		from, strings.Join(to, ", "), mime.BEncoding.Encode("utf-8", strings.Join(strings.Fields(subject), " ")), now.Format(time.RFC1123Z))
	s := base64.StdEncoding.EncodeToString([]byte(text))
	for len(s) > 76 {
		b.WriteString(s[:76] + "\r\n")
		s = s[76:]
	}
	b.WriteString(s + "\r\n")
	return b.Bytes()
}

// MailFile sends one file to an address, or to those of the settings.
func MailFile(ctx context.Context, e config.Email, to, subject, text, name string, data []byte) error {
	if to != "" {
		e.To = []string{to}
	}
	if e.Host == "" || len(e.To) == 0 {
		return errors.New("set up the e-mail server under Notifications first")
	}
	return deliver(ctx, e, attachment(e.Sender(), e.To, subject, text, name, data, time.Now()))
}

func attachment(from string, to []string, subject, text, name string, data []byte, now time.Time) []byte {
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	fmt.Fprintf(&b, "From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMIME-Version: 1.0\r\nContent-Type: multipart/mixed; boundary=%s\r\nAuto-Submitted: auto-generated\r\n\r\n",
		from, strings.Join(to, ", "), mime.BEncoding.Encode("utf-8", strings.Join(strings.Fields(subject), " ")), now.Format(time.RFC1123Z), w.Boundary())
	part := func(h textproto.MIMEHeader, content []byte) {
		h.Set("Content-Transfer-Encoding", "base64")
		p, _ := w.CreatePart(h) // into memory
		s := base64.StdEncoding.EncodeToString(content)
		for len(s) > 76 {
			io.WriteString(p, s[:76]+"\r\n")
			s = s[76:]
		}
		io.WriteString(p, s+"\r\n")
	}
	part(textproto.MIMEHeader{"Content-Type": {"text/plain; charset=utf-8"}}, []byte(text))
	part(textproto.MIMEHeader{"Content-Type": {"application/octet-stream"}, "Content-Disposition": {mime.FormatMediaType("attachment", map[string]string{"filename": name})}}, data)
	w.Close()
	return b.Bytes()
}

func mail(ctx context.Context, e config.Email, subject, text string) error {
	return deliver(ctx, e, message(e.Sender(), e.To, subject, text, time.Now()))
}

func deliver(ctx context.Context, e config.Email, content []byte) error {
	port := e.Port
	if port == 0 {
		port = 587
		if e.Security == "tls" {
			port = 465
		}
	}
	addr := net.JoinHostPort(e.Host, strconv.Itoa(port))
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("the mail server cannot be reached: %w", err)
	}
	defer conn.Close()
	deadline, _ := ctx.Deadline()
	conn.SetDeadline(deadline)
	if e.Security == "tls" {
		conn = tls.Client(conn, &tls.Config{ServerName: e.Host})
	}
	c, err := smtp.NewClient(conn, e.Host)
	if err != nil {
		return fmt.Errorf("the mail server does not answer: %w", err)
	}
	defer c.Close()
	if e.Security == "" || e.Security == "starttls" {
		if err := c.StartTLS(&tls.Config{ServerName: e.Host}); err != nil {
			return fmt.Errorf("the mail server offers no encryption that works: %w", err)
		}
	}
	if e.User != "" {
		// Refuses to send the password over a connection that is not encrypted.
		if err := c.Auth(smtp.PlainAuth("", e.User, e.Password, e.Host)); err != nil {
			return fmt.Errorf("the mail server refused the user name or password: %w", err)
		}
	}
	if err := c.Mail(e.Sender()); err != nil {
		return fmt.Errorf("the mail server refused the sender: %w", err)
	}
	for _, to := range e.To {
		if err := c.Rcpt(to); err != nil {
			return fmt.Errorf("the mail server refused the address %s: %w", to, err)
		}
	}
	w, err := c.Data()
	if err == nil {
		if _, err = w.Write(content); err == nil {
			err = w.Close()
		}
	}
	if err != nil {
		return fmt.Errorf("the mail server did not take the message: %w", err)
	}
	return c.Quit()
}
