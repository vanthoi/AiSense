package web

import "testing"

func TestParseStatus(t *testing.T) {
	l := parseStatus("TITLE,x\nHEADER,CLIENT_LIST,Common Name\nCLIENT_LIST,u1,203.0.113.9:51000,10.78.0.2,,100,200,2026-12-27 00:00:00,1800000000,UNDEF,0,0,AES-256-GCM\nCLIENT_LIST,UNDEF,x,,,0,0,x,1\n")
	if len(l) != 1 || l[0] != (ovpnClient{"u1", "203.0.113.9:51000", "10.78.0.2", 200, 100, 1800000000}) {
		t.Error(l)
	}
}
