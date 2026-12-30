package netlog

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestFile(t *testing.T) {
	l := &File{Dir: t.TempDir(), Keep: func() (int64, int) { return 20 << 20, 0 }}
	at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	long := "aisense:block:default:IN=a SRC=1.2.3.4 " + strings.Repeat("x", 1000)
	for i := range 40000 { // 40 MB
		l.Add(at.Add(time.Duration(i)*time.Second), long)
	}
	l.Flush()
	got := l.Last(100)
	if len(got) != 100 || !got[99].Time.Equal(at.Add(39999*time.Second)) || got[99].Msg != long {
		t.Fatal(len(got))
	}
	if _, err := os.Stat(l.path(3)); err == nil {
		t.Error("more is kept than asked for")
	}
	if got := (&File{Dir: l.Dir}).Last(20000); len(got) != 20000 || got[0].Time.After(got[19999].Time) {
		t.Error("lines of several parts, oldest first", len(got))
	}
	l.Clear()
	if len(l.Last(10)) != 0 {
		t.Error("cleared")
	}
}

func TestDescribe(t *testing.T) {
	p := make([]byte, 40)
	p[0], p[9] = 0x45, 6
	p[3] = 40
	copy(p[12:], []byte{203, 0, 113, 5, 192, 0, 2, 1})
	p[20], p[21], p[22], p[23], p[33] = 0x30, 0x39, 0, 22, 2
	head, ok := header(p)
	e, parsed := Parse(time.Now(), "aisense:block:default:IN=wan0 OUT= "+head)
	if !ok || !parsed || e.Src != "203.0.113.5" || e.Dst != "192.0.2.1" || e.Proto != "tcp" || e.SrcPort != 12345 || e.DstPort != 22 || e.Flags != "SYN" || e.In != "wan0" {
		t.Errorf("%q %+v", head, e)
	}
}
