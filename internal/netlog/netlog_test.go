package netlog

import (
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	e, ok := Parse(time.Now(), "aisense:block:default:IN=wan0 OUT= MAC=00:0c:29 SRC=203.0.113.9 DST=203.0.113.2 LEN=60 TOS=0x00 TTL=52 ID=1 DF PROTO=TCP SPT=40000 DPT=23 WINDOW=1 RES=0x00 SYN URGP=0")
	if !ok || e.Action != "block" || e.Rule != "default" || e.In != "wan0" || e.Src != "203.0.113.9" || e.DstPort != 23 || e.Proto != "tcp" || e.Flags != "SYN" {
		t.Fatalf("%v %+v", ok, e)
	}
	e, ok = Parse(time.Now(), "aisense:block:default:IN=wan0 OUT= SRC=198.51.100.1 DST=203.0.113.2 PROTO=ICMP TYPE=3 CODE=3 [SRC=203.0.113.2 DST=8.8.8.8 PROTO=UDP SPT=5 DPT=53 ]")
	if !ok || e.Proto != "icmp" || e.Dst != "203.0.113.2" {
		t.Fatalf("%v %+v", ok, e)
	}
	if _, ok := Parse(time.Now(), "usb 1-1: new device"); ok {
		t.Error("unrelated line accepted")
	}
}

func TestRingAndSummary(t *testing.T) {
	s, now := &Store{}, time.Now()
	for i := range capacity + 15 {
		s.Add(Entry{Time: now, Action: "block", Src: "203.0.113.9", Proto: "tcp", DstPort: i + 1})
	}
	got, total := s.Query(Filter{Limit: 2})
	if total != capacity || got[0].DstPort != capacity+15 || got[1].DstPort != capacity+14 {
		t.Fatalf("total=%d %+v", total, got)
	}
	if sc := s.Summarize(now.Add(-time.Minute)).Scanners; len(sc) != 1 || sc[0].Key != "203.0.113.9" {
		t.Errorf("%+v", sc)
	}
}
