package pppoe

import (
	"encoding/json"
	"os"

	"golang.org/x/sys/unix"

	"aisense/internal/snapshot"
	"aisense/internal/trace"
)

// After a power cut the provider still believes the old session is open, and
// often allows only one per account: every login is then refused, as if the
// password were wrong, until the old session times out minutes later. So the
// session in use is remembered on disk, and closed before the next login.
type leftover struct {
	Peer    []byte `json:"peer"`
	Own     []byte `json:"own"`
	Session uint16 `json:"session"`
}

func (l leftover) save(path string) {
	if path == "" {
		return
	}
	b, _ := json.Marshal(l)
	if err := snapshot.WriteFile(path, b, 0o600); err != nil {
		trace.Errorf("PPPoE: the session could not be remembered: %v", err)
	}
}

// closing returns the packet that ends the session remembered in path, or nil.
// Ending one that is already gone does no harm.
func closing(path string) []byte {
	var l leftover
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, &l) != nil || len(l.Peer) != 6 || len(l.Own) != 6 || l.Session == 0 {
		return nil
	}
	return buildDiscovery(l.Peer, l.Own, padt, l.Session, nil)
}

func closeLeftover(fd int, path string) bool {
	p := closing(path)
	if p == nil {
		return false
	}
	_, err := unix.Write(fd, p)
	return err == nil
}
