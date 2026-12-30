package notify

import (
	"bufio"
	"context"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"

	"aisense/internal/config"
)

// A file goes to the address given, not to those of the notifications.
func TestMailFile(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	got := make(chan string, 1)
	go func() {
		c, err := l.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		r, all, data := bufio.NewReader(c), "", false
		c.Write([]byte("220 x\r\n"))
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			all += line
			switch {
			case data && line == ".\r\n":
				data = false
				c.Write([]byte("250 ok\r\n"))
			case data:
			case strings.HasPrefix(line, "DATA"):
				data = true
				c.Write([]byte("354 go\r\n"))
			case strings.HasPrefix(line, "QUIT"):
				c.Write([]byte("221 bye\r\n"))
				got <- all
				return
			default:
				c.Write([]byte("250 ok\r\n"))
			}
		}
	}()
	port, _ := strconv.Atoi(l.Addr().String()[len("127.0.0.1:"):])
	ctx, end := context.WithTimeout(context.Background(), 5*time.Second)
	defer end()
	e := config.Email{Host: "127.0.0.1", Port: port, Security: "none", From: "fw@example.com", To: []string{"alerts@example.com"}}
	if err := MailFile(ctx, e, "keep@example.com", "Backup", "Attached.", "a.aisense-backup", []byte("sealed")); err != nil {
		t.Fatal(err)
	}
	s := <-got
	if !strings.Contains(s, "RCPT TO:<keep@example.com>") || strings.Contains(s, "alerts@") || !strings.Contains(s, "filename=a.aisense-backup") {
		t.Fatal(s)
	}
	if err := MailFile(ctx, config.Email{}, "", "", "", "", nil); err == nil {
		t.Fatal("sent with no server set up")
	}
}
