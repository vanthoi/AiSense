package authsrv

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"
)

// Against a real RADIUS server at RADIUS, with the secret "radius-shared" and
// the user ann / ann-secret-pass in Class "staff".
func TestRadiusServer(t *testing.T) {
	address := os.Getenv("RADIUS")
	if address == "" {
		t.Skip("set RADIUS to run this")
	}
	ctx, end := context.WithTimeout(context.Background(), 30*time.Second)
	defer end()
	s := Server{Kind: "radius", Address: address, Secret: "radius-shared", Group: "staff"}
	if err := s.Check(ctx, "ann", "ann-secret-pass"); err != nil {
		t.Fatal(err)
	}
	if err := s.Check(ctx, "ann", "wrong"); !errors.Is(err, ErrRefused) {
		t.Error("wrong password:", err)
	}
	s.Secret = "other"
	if err := s.Check(ctx, "ann", "ann-secret-pass"); err == nil || errors.Is(err, ErrRefused) {
		t.Error("a wrong shared secret must be told apart:", err)
	}
}
