package web

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestUbuntuState(t *testing.T) {
	d := t.TempDir()
	defer func(a, b string, f func(context.Context) bool) { ubuntuLog, rebootRequired, ubuntuRunning = a, b, f }(ubuntuLog, rebootRequired, ubuntuRunning)
	ubuntuLog, rebootRequired = filepath.Join(d, "log"), filepath.Join(d, "reboot")
	ubuntuRunning = func(context.Context) bool { return false }
	state := func() ubuntuState {
		x, err := (&Server{}).ubuntuState(httptest.NewRequest("GET", "/", nil))
		if err != nil {
			t.Fatal(err)
		}
		return x.(ubuntuState)
	}
	if s := state(); s.OK || s.Reboot || !s.Ended.IsZero() {
		t.Fatal("never run:", s)
	}
	os.WriteFile(ubuntuLog, []byte("x\n"+ubuntuResult+"0\n"), 0o600)
	os.WriteFile(rebootRequired, nil, 0o600)
	if s := state(); !s.OK || !s.Reboot || s.Ended.IsZero() {
		t.Fatal("done:", s)
	}
	os.WriteFile(ubuntuLog, []byte("x\n"+ubuntuResult+"100\n"), 0o600)
	if state().OK {
		t.Fatal("a failure reported as done")
	}
}

func TestUbuntuProgress(t *testing.T) {
	log := "x\nGet:1 a\n"
	at := func() ubuntuState { var s ubuntuState; s.progress(log); return s }
	if s := at(); s.Phase != "checking" {
		t.Fatal(s)
	}
	log += "3 upgraded, 1 newly installed, 0 to remove and 0 not upgraded.\n"
	if s := at(); s.Phase != "downloading" || s.Packages != 4 {
		t.Fatal(s)
	}
	log += "Unpacking a\nUnpacking b\nUnpacking c\nUnpacking d\n"
	if s := at(); s.Phase != "installing" || s.Percent != 55 {
		t.Fatal(s)
	}
	log += "Setting up a\nSetting up b\nSetting up c\nSetting up d\n"
	if s := at(); s.Percent != 99 {
		t.Fatal(s)
	}
}
