package syslog

import (
	"net"
	"strings"
	"testing"
	"time"
)

func TestLineAndSend(t *testing.T) {
	raw := []byte(`{"__REALTIME_TIMESTAMP":"1800000000000000","MESSAGE":"hello\nthere","PRIORITY":"4","SYSLOG_IDENTIFIER":"dnsmasq","_PID":"7"}`)
	got := line(raw, "fw", []string{"system"})
	if got != "<28>1 2027-01-15T08:00:00Z fw dnsmasq 7 - - hello there" {
		t.Error(got)
	}
	if line(raw, "fw", []string{"firewall"}) != "" || line([]byte("x"), "fw", []string{"system"}) != "" {
		t.Error("sent what was not asked for")
	}
	l, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Skip(err)
	}
	defer l.Close()
	s := &sender{network: "udp", addr: l.LocalAddr().String()}
	s.send(got)
	l.SetReadDeadline(time.Now().Add(time.Second))
	b := make([]byte, 2000)
	n, _, err := l.ReadFrom(b)
	if err != nil || !strings.HasSuffix(string(b[:n]), "hello there") {
		t.Error(err, string(b[:n]))
	}
}
