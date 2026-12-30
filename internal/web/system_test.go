package web

import (
	"testing"
	"time"
)

func TestCheckCertificate(t *testing.T) {
	crt, key, err := Certificate(t.TempDir(), "fw")
	if err != nil {
		t.Fatal(err)
	}
	other, _, _ := Certificate(t.TempDir(), "fw")
	if err := checkCertificate(crt, key, time.Now()); err != nil {
		t.Error(err)
	}
	if checkCertificate(other, key, time.Now()) == nil || checkCertificate(crt, key, time.Now().AddDate(20, 0, 0)) == nil || checkCertificate([]byte("x"), key, time.Now()) == nil {
		t.Error("a bad pair is accepted")
	}
}

func TestParseUpdates(t *testing.T) {
	got := parseUpdates("Reading...\nInst libc6 [2.42-1] (2.42-2 Ubuntu:26.04/resolute [amd64])\nInst newpkg (1.0 Ubuntu [all])\nConf libc6\n")
	if len(got) != 2 || got[0] != (aptUpdate{"libc6", "2.42-1", "2.42-2"}) || got[1] != (aptUpdate{"newpkg", "", "1.0"}) {
		t.Error(got)
	}
}
