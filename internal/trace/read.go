package trace

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path"
	"strconv"
	"strings"
	"time"
)

// Units are the services of AiSense, for reading them as one story.
var Units = []string{"aisense.service", "aisense-firewall.service", "aisense-web.service", "aisense-pppoe.service", "aisense-wifi.service"}

// Line is an entry of the journal.
type Line struct {
	Time   time.Time `json:"time"`
	Level  string    `json:"level"` // error | warning | detail | ""
	Unit   string    `json:"unit"`
	Text   string    `json:"text"`
	Module string    `json:"module,omitempty"`
	Code   string    `json:"code,omitempty"`  // engine/wans.go:38
	Calls  string    `json:"calls,omitempty"` // the lines that led there, nearest first
}

func (l Line) String() string {
	s := l.Time.Local().Format("2006-01-02 15:04:05.000")
	if l.Level != "" {
		s += " " + strings.ToUpper(l.Level)
	}
	if l.Code != "" {
		s += " " + l.Code
	} else {
		s += " " + strings.TrimSuffix(l.Unit, ".service")
	}
	s += ": " + l.Text
	if l.Calls != "" && l.Level != "" {
		s += "  [" + l.Calls + "]"
	}
	return s
}

// Priority is the option of journalctl for a level: "warning", "detail" or anything else for the usual lines.
func Priority(level string) string {
	switch level {
	case "warning":
		return "-p4"
	case "detail":
		return "-p7"
	}
	return "-p6"
}

// Read runs journalctl with args and returns its lines, oldest first.
func Read(args ...string) ([]Line, error) {
	args = append([]string{"--namespace=*", "-o", "json", "--no-pager", "--output-fields=MESSAGE,PRIORITY,_SYSTEMD_UNIT,UNIT,CODE_FILE,CODE_LINE,AISENSE_MODULE,AISENSE_CALLS"}, args...)
	// A journal on a failing disk may never answer.
	ctx, end := context.WithTimeout(context.Background(), 30*time.Second)
	defer end()
	b, err := exec.CommandContext(ctx, "journalctl", args...).Output()
	if err != nil {
		return nil, fmt.Errorf("journalctl: %w", err)
	}
	return parse(b), nil
}

func parse(b []byte) []Line {
	out := []Line{}
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var e struct {
			Time     string          `json:"__REALTIME_TIMESTAMP"`
			Priority string          `json:"PRIORITY"`
			Unit     string          `json:"_SYSTEMD_UNIT"`
			About    string          `json:"UNIT"` // set on systemd's own messages about a unit
			Message  json.RawMessage `json:"MESSAGE"`
			File     string          `json:"CODE_FILE"`
			Line     string          `json:"CODE_LINE"`
			Module   string          `json:"AISENSE_MODULE"`
			Calls    string          `json:"AISENSE_CALLS"`
		}
		if json.Unmarshal(sc.Bytes(), &e) != nil {
			continue
		}
		us, _ := strconv.ParseInt(e.Time, 10, 64)
		l := Line{Time: time.UnixMicro(us), Unit: e.Unit, Text: text(e.Message)}
		if e.About != "" {
			l.Unit = e.About
		}
		if e.Module != "" { // systemd names its own source as well
			l.Module, l.Calls = e.Module, e.Calls
			l.Code = path.Join(path.Base(path.Dir(e.File)), path.Base(e.File)) + ":" + e.Line
		}
		switch {
		case e.Priority != "" && e.Priority <= "3", strings.HasPrefix(l.Text, "panic: "), strings.HasPrefix(l.Text, "fatal error: "):
			l.Level = "error"
		case e.Priority == "4":
			l.Level = "warning"
		case e.Priority == "7":
			l.Level = "detail"
		}
		out = append(out, l)
	}
	return out
}

// text decodes a journal field, which is an array of bytes when it is not
// valid UTF-8.
func text(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var n []int // []byte would expect base64
	if json.Unmarshal(raw, &n) != nil {
		return ""
	}
	b := make([]byte, len(n))
	for i, v := range n {
		b[i] = byte(v)
	}
	return strings.ToValidUTF8(string(b), "?")
}
