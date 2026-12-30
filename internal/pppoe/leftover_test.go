package pppoe

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestLeftoverSessionIsClosed(t *testing.T) {
	f := filepath.Join(t.TempDir(), "session.json")
	if closing(f) != nil || closing("") != nil {
		t.Error("nothing to close yet")
	}
	peer, own := []byte{2, 0, 0, 0, 0, 9}, []byte{2, 0, 0, 0, 0, 1}
	leftover{peer, own, 0x1234}.save(f)
	d, err := parseDiscovery(closing(f))
	if err != nil || d.code != padt || d.sid != 0x1234 || !bytes.Equal(d.src, own) || !bytes.Equal(closing(f)[:6], peer) {
		t.Errorf("%+v %v", d, err)
	}
	os.WriteFile(f, make([]byte, 40), 0o600) // damaged by the same power cut
	if closing(f) != nil {
		t.Error("a damaged file must be ignored")
	}
}
