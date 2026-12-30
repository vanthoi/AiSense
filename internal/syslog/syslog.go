// Package syslog sends copies of the log to servers elsewhere.
package syslog

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"aisense/internal/compile"
	"aisense/internal/config"
	"aisense/internal/netlog"
	"aisense/internal/trace"
)

type record struct {
	Time       string `json:"__REALTIME_TIMESTAMP"`
	Message    any    `json:"MESSAGE"` // a list of bytes when it is not text
	Priority   string `json:"PRIORITY"`
	Identifier string `json:"SYSLOG_IDENTIFIER"`
	Unit       string `json:"_SYSTEMD_UNIT"`
	PID        string `json:"_PID"`
}

// line writes a journal record the way syslog servers read it (RFC 5424), or ""
// when the settings do not ask for it.
func line(raw []byte, host string, send []string) string {
	var r record
	if json.Unmarshal(raw, &r) != nil {
		return ""
	}
	msg, ok := r.Message.(string)
	if !ok || msg == "" {
		return ""
	}
	kind, facility := "system", 3 // daemon
	if strings.Contains(msg, compile.LogPrefix) {
		kind, facility = "firewall", 16 // local0
	}
	if !slices.Contains(send, kind) {
		return ""
	}
	sev, err := strconv.Atoi(r.Priority)
	if err != nil || sev < 0 || sev > 7 {
		sev = 6
	}
	us, _ := strconv.ParseInt(r.Time, 10, 64)
	name := r.Identifier
	if name == "" {
		name = "-"
	}
	pid := r.PID
	if pid == "" {
		pid = "-"
	}
	return fmt.Sprintf("<%d>1 %s %s %s %s - - %s", facility*8+sev, time.UnixMicro(us).UTC().Format(time.RFC3339Nano), host, strings.ReplaceAll(name, " ", "_"), pid,
		strings.NewReplacer("\n", " ", "\r", " ").Replace(msg))
}

// firewallLine writes one line of the firewall log the way line does.
func firewallLine(l netlog.Line, host string) string {
	return fmt.Sprintf("<%d>1 %s %s kernel - - - %s", 16*8+4, l.Time.UTC().Format(time.RFC3339Nano), host, l.Msg)
}

type sender struct {
	network, addr string
	c             net.Conn
	retry         time.Time
}

// send never waits long: a server that is away loses lines, nothing else.
func (s *sender) send(text string) {
	if s.c == nil {
		if time.Now().Before(s.retry) {
			return
		}
		c, err := net.DialTimeout(s.network, s.addr, 2*time.Second)
		if err != nil {
			s.retry = time.Now().Add(30 * time.Second)
			trace.Errorf("logs cannot be sent to %s: %v", s.addr, err)
			return
		}
		s.c = c
	}
	if s.network == "tcp" {
		text += "\n"
	}
	s.c.SetWriteDeadline(time.Now().Add(2 * time.Second))
	if _, err := s.c.Write([]byte(text)); err != nil {
		s.c.Close()
		s.c, s.retry = nil, time.Now().Add(5*time.Second)
	}
}

// follow sends new lines until the settings change or ctx ends.
func follow(ctx context.Context, logs *netlog.Store, c *config.Config, changed func() bool) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd := exec.CommandContext(ctx, "journalctl", "--namespace=*", "-f", "-n", "0", "-o", "json")
	out, err := cmd.StdoutPipe()
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		trace.Errorf("logs cannot be read for sending: %v", err)
		return
	}
	defer cmd.Wait()
	go func() {
		for ctx.Err() == nil {
			select {
			case <-ctx.Done():
			case <-time.After(5 * time.Second):
				if changed() {
					cancel()
				}
			}
		}
	}()
	network := "udp"
	if c.Logs.RemoteTCP {
		network = "tcp"
	}
	var to []*sender
	for _, s := range c.Logs.Remote {
		if addr, err := config.SyslogServer(s); err == nil {
			to = append(to, &sender{network: network, addr: addr})
		}
	}
	var mu sync.Mutex // one line at a time, from the journal or the firewall
	send := func(t string) {
		if t == "" {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		for _, s := range to {
			s.send(t)
		}
	}
	var done sync.WaitGroup
	stop := func() {}
	if logs != nil && slices.Contains(c.Logs.Send, "firewall") {
		// The firewall log does not go through the journal.
		came, end := logs.Listen()
		stop = func() { end(); done.Wait() }
		done.Go(func() {
			for l := range came {
				send(firewallLine(l, c.Hostname))
			}
		})
	}
	lines := bufio.NewScanner(out)
	lines.Buffer(make([]byte, 64<<10), 1<<20)
	for lines.Scan() {
		send(line(lines.Bytes(), c.Hostname, c.Logs.Send))
	}
	stop()
	for _, s := range to {
		if s.c != nil {
			s.c.Close()
		}
	}
}

// Loop sends the log to the servers of the settings in effect.
func Loop(ctx context.Context, logs *netlog.Store, live func() *config.Config) {
	key := func(c *config.Config) string {
		return fmt.Sprint(c.Hostname, c.Logs.Remote, c.Logs.RemoteTCP, c.Logs.Send)
	}
	for ctx.Err() == nil {
		if c := live(); c != nil && len(c.Logs.Remote) > 0 && len(c.Logs.Send) > 0 {
			k := key(c)
			follow(ctx, logs, c, func() bool { n := live(); return n == nil || key(n) != k })
		}
		select {
		case <-ctx.Done():
		case <-time.After(5 * time.Second):
		}
	}
}
