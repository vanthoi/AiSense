package notify

import (
	"bufio"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"aisense/internal/config"
)

func TestReport(t *testing.T) {
	n := config.Notify{Webhook: config.Webhook{Enabled: true, URL: "http://x"}, Off: []string{"security"}, Gap: -1}
	r, down := NewReporter(), true
	var got []string
	r.Send = func(_ context.Context, _ config.Notify, _, subject, text string) error {
		if down {
			return errors.New("no Internet")
		}
		got = append(got, text)
		return nil
	}
	lost := []Problem{{"wan", "internet", "WAN is down", "WAN is up again", Danger, ""}}
	at := time.Unix(1_800_000_000, 0)
	look := func(p []Problem, e ...Event) { r.Look(n, at, p, e); r.Flush(context.Background(), n, "fw") }
	look(lost) // once is not enough
	look(nil)
	look(nil)
	look(lost)
	look(lost, Event{"security", "not wanted", Warn, ""})
	look(lost) // told once only
	if len(got) != 0 || r.Failures()["webhook"] != "no Internet" {
		t.Fatal(got, r.Failures())
	}
	down = false
	look(nil)
	look(nil)
	all := strings.Join(got, "\n")
	if strings.Count(all, "WAN is down") != 1 || strings.Count(all, "WAN is up again") != 1 || strings.Contains(all, "not wanted") || len(r.Failures()) != 0 {
		t.Error(got)
	}
}

func TestSend(t *testing.T) {
	var path, body string
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		b, _ := io.ReadAll(q.Body)
		path, body = q.URL.Path, string(b)
		if strings.Contains(body, "refuse") {
			http.Error(w, "bad chat", 400)
		}
	}))
	TelegramAPI = web.URL
	n := config.Notify{Telegram: config.Telegram{Enabled: true, Token: "123:secret", Chat: "42"}}
	if err := Send(context.Background(), n, "telegram", "S", "hello"); err != nil || path != "/bot123:secret/sendMessage" || !strings.Contains(body, `"chat_id":"42"`) {
		t.Fatal(err, path, body)
	}
	if err := Send(context.Background(), n, "telegram", "S", "refuse"); err == nil || !strings.Contains(err.Error(), "bad chat") {
		t.Error(err)
	}
	web.Close()
	if err := Send(context.Background(), n, "telegram", "S", "x"); err == nil || strings.Contains(err.Error(), "secret") {
		t.Error("the token must not show", err)
	}

	// A mail server that speaks just enough.
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	defer l.Close()
	mailed := make(chan string, 1)
	go func() {
		c, _ := l.Accept()
		defer c.Close()
		in, data, all := bufio.NewScanner(c), false, ""
		io.WriteString(c, "220 hi\r\n")
		for in.Scan() {
			s := in.Text()
			all += s + "\n"
			switch {
			case data && s == ".":
				data = false
				io.WriteString(c, "250 ok\r\n")
			case data:
			case strings.HasPrefix(s, "DATA"):
				data = true
				io.WriteString(c, "354 go\r\n")
			case strings.HasPrefix(s, "QUIT"):
				io.WriteString(c, "221 bye\r\n")
				mailed <- all
				return
			default:
				io.WriteString(c, "250 ok\r\n")
			}
		}
	}()
	host, port, _ := net.SplitHostPort(l.Addr().String())
	p, _ := strconv.Atoi(port)
	n.Email = config.Email{Enabled: true, Host: host, Port: p, Security: "none", From: "fw@example.com", To: []string{"me@example.com"}}
	if err := Send(context.Background(), n, "email", "C\u1ea3nh b\u00e1o\r\nBcc: x", "WAN m\u1ea5t"); err != nil {
		t.Fatal(err)
	}
	m := <-mailed
	if !strings.Contains(m, "RCPT TO:<me@example.com>") || strings.Contains(m, "\nBcc:") || !strings.Contains(m, base64.StdEncoding.EncodeToString([]byte("WAN m\u1ea5t"))) {
		t.Error(m)
	}
}
