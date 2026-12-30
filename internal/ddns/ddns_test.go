package ddns

import (
	"io"
	"net/http"
	"net/netip"
	"strings"
	"testing"
	"time"

	"aisense/internal/config"
)

type fake func(*http.Request) string

func (f fake) RoundTrip(r *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(f(r)))}, nil
}

func TestPass(t *testing.T) {
	var asked []string
	answer := "good 203.0.113.5"
	u := New()
	u.client = func(string) *http.Client {
		return &http.Client{Transport: fake(func(r *http.Request) string {
			asked = append(asked, r.Method+" "+r.URL.String())
			switch {
			case strings.HasSuffix(r.URL.Path, "/zones"):
				return `{"result":[{"id":"z1"}]}`
			case strings.Contains(r.URL.Path, "dns_records"):
				if r.Method == "GET" {
					return `{"result":[{"id":"r1","content":"9.9.9.9"}]}`
				}
				return `{"result":{}}`
			}
			return answer
		})}
	}
	ip := netip.MustParseAddr("203.0.113.5")
	u.address = func(string) (netip.Addr, error) { return ip, nil }
	c := config.Default([]config.Interface{{ID: "wan", Name: "WAN", Device: "wan0", Type: "wan", Mode: "dhcp"}})
	c.DDNS = []config.DynDNS{{ID: "a", Provider: "noip", Interface: "wan", Host: "home.example.net", User: "u", Password: "p"}}
	now := time.Now()
	u.Pass(c, now, "")
	if len(asked) != 1 || !strings.Contains(asked[0], "myip=203.0.113.5") || u.Status()[0].IP != ip.String() {
		t.Fatal(asked, u.Status())
	}
	if u.Pass(c, now.Add(time.Hour), ""); len(asked) != 1 {
		t.Error("told again without a change")
	}
	ip, answer = netip.MustParseAddr("203.0.113.6"), "badauth"
	u.Pass(c, now.Add(2*time.Hour), "")
	if len(asked) != 2 || !strings.Contains(u.Status()[0].Error, "badauth") {
		t.Error(asked, u.Status())
	}
	if u.Pass(c, now.Add(2*time.Hour+time.Minute), ""); len(asked) != 2 {
		t.Error("tried again at once after a refusal")
	}
	asked = nil
	c.DDNS = []config.DynDNS{{ID: "b", Provider: "cloudflare", Interface: "wan", Host: "home.example.net", Zone: "example.net", Password: "t"}}
	u.Pass(c, now, "")
	if len(asked) != 3 || !strings.HasPrefix(asked[2], "PATCH ") || len(u.Status()) != 1 || u.Status()[0].Error != "" {
		t.Error(asked, u.Status())
	}
}
