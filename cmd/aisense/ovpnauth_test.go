package main

import (
	"os"
	"path/filepath"
	"testing"

	"aisense/internal/password"
)

func TestOpenVPNAuth(t *testing.T) {
	d := t.TempDir()
	hash, err := password.Hash("a-long-password")
	if err != nil {
		t.Fatal(err)
	}
	list, given := filepath.Join(d, "list"), filepath.Join(d, "given")
	os.WriteFile(list, []byte("u1\t"+hash+"\n"), 0o600)
	try := func(cn, pw string) error {
		os.WriteFile(given, []byte("name\n"+pw+"\n"), 0o600)
		return ovpnAuth(list, given, cn, d)
	}
	if try("u2", "") != nil || try("u1", "a-long-password") != nil {
		t.Error("refused one who may connect")
	}
	if try("u1", "") == nil || try("u1", "wrong") == nil {
		t.Error("let in without the password")
	}
	for range ovpnTries {
		try("u1", "wrong")
	}
	if try("u1", "a-long-password") == nil {
		t.Error("guessing is not stopped")
	}
}
