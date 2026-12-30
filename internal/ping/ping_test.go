package ping

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStep(t *testing.T) {
	var got []string
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = append(got, string(b))
		w.WriteHeader(status)
	}))
	defer srv.Close()
	s := New("0.22.2", filepath.Join(t.TempDir(), "ping.json"))
	s.url = srv.URL
	ctx, now := context.Background(), time.Now()
	step := func(on bool, after time.Duration, want int, fails bool) {
		t.Helper()
		if err := s.step(ctx, on, now.Add(after)); (err != nil) != fails {
			t.Fatalf("after %v: %v", after, err)
		}
		if len(got) != want {
			t.Fatalf("after %v: %d sent, want %d", after, len(got), want)
		}
	}
	step(false, 0, 0, false) // turned off
	step(true, 0, 1, false)
	step(true, time.Hour, 1, false) // once a day
	step(true, 25*time.Hour, 2, false)
	if got[0] != got[1] {
		t.Fatal("the number changed", got)
	}
	status = http.StatusInternalServerError
	step(true, 50*time.Hour, 3, true)
	step(true, 50*time.Hour+time.Minute, 3, false) // not again at once
	status = http.StatusOK
	step(true, 52*time.Hour, 4, false)
	step(false, 53*time.Hour, 4, false)
	if _, err := os.Stat(s.file); !os.IsNotExist(err) {
		t.Fatal("the number is still kept")
	}
	step(true, 54*time.Hour, 5, false)
	if got[4] == got[0] {
		t.Fatal("the old number came back")
	}
}
