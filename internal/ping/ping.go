// Package ping counts the machines that run AiSense. It is on unless the
// administrator turns it off, and General settings says so. Once a day a random number made for this
// purpose and the version of AiSense are sent, nothing else; the server takes
// the country from the connection and keeps no address. dev/ping/worker.js is
// the other end.
package ping

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"aisense/internal/trace"
)

// Address is where the sign of life goes.
const Address = "https://aisense-ping.aisense-app.workers.dev/ping"

const every, again, wait = 24 * time.Hour, time.Hour, 15 * time.Minute

// Sender remembers the number of this machine and when it was last counted.
type Sender struct {
	url, version, file string
	tried              time.Time
}

type memory struct {
	ID   string    `json:"id"`
	Sent time.Time `json:"sent,omitzero"`
}

func New(version, file string) *Sender { return &Sender{url: Address, version: version, file: file} }

// Loop sends while on says so. It waits first: whoever installs a machine has
// that time to turn it off before anything has left.
func (s *Sender) Loop(ctx context.Context, on func() bool) {
	for t := time.NewTimer(wait); ; t.Reset(time.Minute) {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		if err := s.step(ctx, on(), time.Now()); err != nil {
			trace.Detail("counting this machine: %v", err) // offline, or blocked: not a fault of the firewall
		}
	}
}

func (s *Sender) step(ctx context.Context, on bool, now time.Time) error {
	if s.version == "dev" { // a build of one's own is not a release
		return nil
	}
	if !on { // the number is forgotten: turned on again, it is another one
		s.tried = time.Time{}
		if err := os.Remove(s.file); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	var m memory
	if b, err := os.ReadFile(s.file); err == nil {
		_ = json.Unmarshal(b, &m) // a damaged file makes a new number
	}
	since := now.Sub(m.Sent)
	if since >= 0 && since < every || now.Sub(s.tried) < again {
		return nil
	}
	s.tried = now
	if m.ID == "" {
		r := make([]byte, 16)
		if _, err := rand.Read(r); err != nil {
			return err
		}
		m.ID = fmt.Sprintf("%x", r)
		if err := s.save(m); err != nil { // kept before it is sent, or one machine counts twice
			return err
		}
	}
	body, _ := json.Marshal(map[string]string{"id": m.ID, "version": s.version})
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "AiSense") // the server's filter may refuse the library's own name
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("the server answered %s", res.Status)
	}
	m.Sent = now
	return s.save(m)
}

func (s *Sender) save(m memory) error {
	b, _ := json.Marshal(m)
	return os.WriteFile(s.file, b, 0o600)
}
