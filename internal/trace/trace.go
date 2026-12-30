// Package trace writes the log of AiSense so that a line leads to the code it
// comes from: every line carries its module, file, line number and the calls
// that led there. In the systemd journal these are separate fields, so the
// message stays readable; elsewhere they stand in front of it.
//
// Use log.Printf for what an administrator should know, Warnf and Errorf for
// trouble, and Detail for what only helps to find a fault. Never write
// passwords, keys or the contents of requests.
package trace

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Levels, as in syslog.
const (
	levelError   = 3
	levelWarning = 4
	levelInfo    = 6
	levelDetail  = 7
)

// repeat counts a line within a minute.
type repeat struct {
	since time.Time
	n     int
}

var out struct {
	sync.Mutex
	journal net.Conn  // nil: plain text to text
	text    io.Writer // nil: not set up, as in tests of other packages
	told    map[string]*repeat
}

// Setup sends everything written with package log, and with this one, to the
// journal when systemd runs the program, and to stderr otherwise.
func Setup() {
	var j net.Conn
	if os.Getenv("JOURNAL_STREAM") != "" {
		j, _ = net.Dial("unixgram", "/run/systemd/journal/socket")
	}
	setup(j, os.Stderr)
}

func setup(j net.Conn, text io.Writer) {
	out.Lock()
	out.journal, out.text, out.told = j, text, map[string]*repeat{}
	out.Unlock()
	log.SetFlags(0)
	log.SetOutput(stdlog{})
}

// Errorf reports something that failed.
func Errorf(f string, a ...any) { write(levelError, fmt.Sprintf(f, a...)) }

// Warnf reports something an administrator should look at.
func Warnf(f string, a ...any) { write(levelWarning, fmt.Sprintf(f, a...)) }

// Detail notes a step. It is hidden unless asked for. The same line is written
// five times a minute at most, so it may be used in loops.
func Detail(f string, a ...any) { write(levelDetail, fmt.Sprintf(f, a...)) }

// stdlog receives what package log writes.
type stdlog struct{}

func (stdlog) Write(b []byte) (int, error) {
	msg, level := string(b), levelInfo
	switch {
	case strings.HasPrefix(msg, "WARNING: "):
		level = levelWarning
	case strings.HasPrefix(msg, "http: TLS handshake error"): // every browser that does not know the certificate
		level = levelDetail
	case strings.HasPrefix(msg, "http: panic"):
		level = levelError
	}
	write(level, msg)
	return len(b), nil
}

func write(level int, msg string) {
	msg = strings.TrimRight(msg, "\n")
	out.Lock()
	defer out.Unlock()
	if out.text == nil {
		if level != levelDetail {
			log.Print(msg)
		}
		return
	}
	at := here()
	if level == levelDetail {
		k := msg
		if len(at) > 0 {
			k = at[0].String() + msg
		}
		if len(out.told) > 2000 {
			clear(out.told)
		}
		r := out.told[k]
		if r == nil || time.Since(r.since) >= time.Minute {
			r = &repeat{since: time.Now()}
			out.told[k] = r
		}
		if r.n++; r.n > 5 {
			return
		} else if r.n == 5 {
			msg += " (said 5 times within a minute, the next ones are left out)"
		}
	}
	if out.journal != nil {
		if _, err := out.journal.Write(entry(level, msg, at)); err == nil {
			return
		}
	}
	where := ""
	if len(at) > 0 {
		where = at[0].String() + ": "
	}
	if level == levelDetail {
		where += "detail: "
	}
	fmt.Fprintln(out.text, where+msg)
}

// place is a line of the source.
type place struct {
	File string // internal/engine/wans.go
	Line int
	Func string
}

// String is short: the package directory, the file and the line.
func (p place) String() string {
	return path.Join(path.Base(path.Dir(p.File)), path.Base(p.File)) + ":" + strconv.Itoa(p.Line)
}

func (p place) module() string {
	if m := path.Base(path.Dir(p.File)); !strings.HasPrefix(p.File, "cmd/") {
		return m
	}
	return "main"
}

// Functions that only pass a message on; the place is who called them.
var helpers = []string{"rescue.log", "engine.Exec", "engine.ExecFor", "engine.(*Engine).logIf", "engine.(*Engine).step", "engine.(*Engine).incident", "engine.(*Engine).Note", "pppoe.Config.logf", "pppoe.Config.warnf", "pppoe.Config.detail", "gateway.ip", "engine.nftOut"}

// here lists the lines of AiSense that led to the message, the nearest first.
func here() (l []place) {
	pc := make([]uintptr, 40)
	frames := runtime.CallersFrames(pc[:runtime.Callers(3, pc)])
	var other *place
	for {
		f, more := frames.Next()
		i := max(strings.LastIndex(f.File, "/internal/"), strings.LastIndex(f.File, "/cmd/aisense/"))
		ours := i >= 0 && (strings.Contains(f.Function, "aisense/") || strings.HasPrefix(f.Function, "main."))
		name := f.Function[strings.LastIndex(f.Function, "/")+1:]
		switch {
		case ours && !strings.HasPrefix(name, "trace.") && !slices.Contains(helpers, name):
			l = append(l, place{f.File[i+1:], f.Line, name})
		case !ours && other == nil && f.File != "" && !strings.HasPrefix(name, "log.") && !strings.HasPrefix(name, "runtime."):
			other = &place{f.File, f.Line, name} // such as net/http
		}
		if !more || len(l) == 7 {
			break
		}
	}
	if len(l) == 0 && other != nil {
		l = append(l, *other)
	}
	return l
}

func calls(at []place) string {
	s := []string{}
	for _, p := range at[1:] {
		s = append(s, p.String())
	}
	return strings.Join(s, " < ")
}

// entry is a message in the protocol of the journal.
func entry(level int, msg string, at []place) []byte {
	if len(msg) > 32<<10 {
		msg = msg[:32<<10] + "..."
	}
	var b bytes.Buffer
	put := func(k, v string) {
		b.WriteString(k)
		if strings.Contains(v, "\n") {
			b.WriteByte('\n')
			binary.Write(&b, binary.LittleEndian, uint64(len(v)))
			b.WriteString(v)
		} else {
			b.WriteString("=" + v)
		}
		b.WriteByte('\n')
	}
	put("MESSAGE", msg)
	put("PRIORITY", strconv.Itoa(level))
	put("SYSLOG_IDENTIFIER", "aisense")
	if len(at) > 0 {
		put("CODE_FILE", at[0].File)
		put("CODE_LINE", strconv.Itoa(at[0].Line))
		put("CODE_FUNC", at[0].Func)
		put("AISENSE_MODULE", at[0].module())
		if len(at) > 1 {
			put("AISENSE_CALLS", calls(at))
		}
	}
	return b.Bytes()
}
