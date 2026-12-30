package pppoe

import (
	"context"
	"crypto/md5"
	"crypto/rand"
	"errors"
	"os"
	"testing"
	"time"

	"aisense/internal/authsrv"
)

// CHAP and MS-CHAPv2 against a real RADIUS server at RADIUS, with the secret
// "radius-shared" and the user ann / ann-secret-pass in Class "staff".
func TestRadiusChallenge(t *testing.T) {
	address := os.Getenv("RADIUS")
	if address == "" {
		t.Skip("set RADIUS to run this")
	}
	ctx, end := context.WithTimeout(context.Background(), 30*time.Second)
	defer end()
	s := authsrv.Server{Kind: "radius", Address: address, Secret: "radius-shared", Group: "staff"}
	ours, peer := make([]byte, 16), make([]byte, 16)
	rand.Read(ours)
	rand.Read(peer)

	for _, password := range []string{"ann-secret-pass", "wrong"} {
		h := md5.Sum(append(append([]byte{7}, password...), ours...))
		_, chap := s.CheckChallenge(ctx, "ann", authsrv.Challenge{ID: 7, Challenge: ours, Response: h[:]})
		response := ntResponse(ours, peer, "ann", password)
		proof, ms := s.CheckChallenge(ctx, "ann", authsrv.Challenge{MSCHAP: true, ID: 7, Challenge: ours, Peer: peer, Response: response})
		if password == "wrong" {
			if !errors.Is(chap, authsrv.ErrRefused) || !errors.Is(ms, authsrv.ErrRefused) {
				t.Error("wrong password:", chap, "|", ms)
			}
			continue
		}
		if chap != nil {
			t.Error("CHAP:", chap)
		}
		if want := msSuccess(ours, peer, response, "ann", password); ms != nil || proof != want {
			t.Errorf("MS-CHAPv2: %v, proof %q, want %q", ms, proof, want)
		}
	}
}
