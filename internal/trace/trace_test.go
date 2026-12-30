package trace

import (
	"bytes"
	"io"
	"log"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func helper() { Errorf("cannot %s", "start") }

func TestPlace(t *testing.T) {
	defer func() { out.text, out.journal = nil, nil; log.SetOutput(io.Discard) }()
	// The names of functions in this package are skipped, so pretend a little.
	p := place{"internal/engine/wans.go", 38, "engine.(*Engine).hangUp"}
	if p.String() != "engine/wans.go:38" || p.module() != "engine" || (place{File: "cmd/aisense/main.go"}).module() != "main" {
		t.Error(p, p.module())
	}
	e := string(entry(levelError, "two\nlines", []place{p, {"internal/web/web.go", 9, "x"}}))
	for _, want := range []string{"MESSAGE\n\x09\x00\x00\x00\x00\x00\x00\x00two\nlines\n", "PRIORITY=3\n", "CODE_FILE=internal/engine/wans.go\n", "CODE_LINE=38\n", "AISENSE_MODULE=engine\n", "AISENSE_CALLS=web/web.go:9\n"} {
		if !strings.Contains(e, want) {
			t.Errorf("no %q in %q", want, e)
		}
	}
	var b bytes.Buffer
	setup(nil, &b)
	helper()
	log.Print("WARNING: x")
	for range 9 {
		Detail("again")
	}
	if s := b.String(); !strings.Contains(s, "cannot start\n") || !strings.Contains(s, "WARNING: x\n") || strings.Count(s, "detail: again") != 5 {
		t.Error(s)
	}
}

func TestJournal(t *testing.T) {
	defer func() { out.text, out.journal = nil, nil; log.SetOutput(io.Discard) }()
	f := filepath.Join(t.TempDir(), "s")
	l, err := net.ListenPacket("unixgram", f)
	if err != nil {
		t.Fatal(err)
	}
	c, err := net.Dial("unixgram", f)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	setup(c, &b)
	log.Printf("hello")
	r := make([]byte, 4096)
	l.SetReadDeadline(time.Now().Add(time.Second))
	n, _, err := l.ReadFrom(r)
	if err != nil || !strings.Contains(string(r[:n]), "MESSAGE=hello\nPRIORITY=6\nSYSLOG_IDENTIFIER=aisense\n") || b.Len() > 0 {
		t.Errorf("%q %v %q", r[:n], err, b.String())
	}
	l.Close() // the journal is gone: nothing may be lost
	log.Print("still here")
	if !strings.Contains(b.String(), "still here") {
		t.Error("lost")
	}
}

func TestParse(t *testing.T) {
	l := parse([]byte(`{"__REALTIME_TIMESTAMP":"1000000","PRIORITY":"3","_SYSTEMD_UNIT":"aisense.service","MESSAGE":"no","CODE_FILE":"internal/engine/wans.go","CODE_LINE":"38","AISENSE_MODULE":"engine","AISENSE_CALLS":"web/web.go:9"}
{"__REALTIME_TIMESTAMP":"2","PRIORITY":"6","MESSAGE":"panic: runtime error"}
{"__REALTIME_TIMESTAMP":"2","PRIORITY":"6","CODE_FILE":"src/core/job.c","CODE_LINE":"7","UNIT":"a.service","MESSAGE":[60,255]}
`))
	if len(l) != 3 || l[0].Code != "engine/wans.go:38" || !strings.HasSuffix(l[0].String(), " ERROR engine/wans.go:38: no  [web/web.go:9]") || l[1].Level != "error" || l[2].Code != "" || l[2].Text != "<?" {
		t.Errorf("%+v %s", l, l[0])
	}
}
