// Package update asks the update server whether a newer AiSense has been
// published. It only tells; nothing is downloaded or installed.
package update

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"aisense/internal/config"
	"aisense/internal/trace"
)

// Release is the newest one the server has.
type Release struct {
	Version string `json:"version"`
	URL     string `json:"url"` // where to read about it and fetch it
	// The package and its signature, both empty when the release has none and
	// can only be installed by hand.
	Package   string `json:"package,omitempty"`
	Signature string `json:"signature,omitempty"`
}

// View is what the server said last; empty when it could not be asked.
type View struct {
	Source string `json:"source"`
	Release
	Newer   bool `json:"newer"`
	Reached bool `json:"reached"`
}

type Checker struct {
	current string
	mu      sync.Mutex
	view    View
	asked   time.Time
	LogFile string // where every check is written down
}

func New(current string) *Checker { return &Checker{current: current} }

func (c *Checker) View() View {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.view
}

// Loop asks once a day, sooner when the server could not be reached or another
// one was entered.
func (c *Checker) Loop(ctx context.Context, live func() *config.Config) {
	for t := time.NewTicker(time.Minute); ; {
		source := live().ReleaseSource()
		c.mu.Lock()
		wait := 24 * time.Hour
		if !c.view.Reached {
			wait = time.Hour
		}
		due := source != c.view.Source || source != "" && time.Since(c.asked) >= wait
		c.mu.Unlock()
		if due {
			c.Check(ctx, source)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Check asks now.
func (c *Checker) Check(ctx context.Context, source string) View {
	v := View{Source: source}
	if source != "" {
		ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		defer cancel()
		r, err := ask(ctx, address(source))
		if err != nil {
			trace.Detail("the update server cannot be asked: %v", err)
			Note(c.LogFile, "%s: could not be asked: %v", source, err)
		} else {
			v.Release, v.Reached, v.Newer = r, true, newer(r.Version, c.current)
			if v.Newer {
				Note(c.LogFile, "%s: version %s is available, this machine runs %s", source, r.Version, c.current)
			} else {
				Note(c.LogFile, "%s: no newer version, %s is the latest released", source, r.Version)
			}
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.view, c.asked = v, time.Now()
	return v
}

var githubAPI = "https://api.github.com"

// address turns "owner/repository" into where GitHub tells the latest release.
func address(source string) string {
	if strings.HasPrefix(source, "https://") {
		return source
	}
	api := githubAPI
	if v := os.Getenv("AISENSE_GITHUB_API"); v != "" {
		api = v
	}
	return api + "/repos/" + source + "/releases/latest"
}

// ask reads an answer in GitHub's form, or {"version": "...", "url": "..."}.
func ask(ctx context.Context, url string) (Release, error) {
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Release{}, err
	}
	r.Header.Set("User-Agent", "AiSense")
	r.Header.Set("Accept", "application/json")
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		return Release{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf("the server answered %s", res.Status)
	}
	var a struct {
		Tag     string `json:"tag_name"`
		Page    string `json:"html_url"`
		Version string `json:"version"`
		URL     string `json:"url"`
		Package string `json:"package"`
		Sig     string `json:"signature"`
		Assets  []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&a); err != nil {
		return Release{}, err
	}
	out := Release{Version: strings.TrimPrefix(a.Version, "v"), URL: a.URL, Package: a.Package, Signature: a.Sig}
	if a.Tag != "" { // GitHub: its "url" is for programs
		out = Release{Version: strings.TrimPrefix(a.Tag, "v"), URL: a.Page}
		// One package for every processor; the name is from when there was one.
		name := "aisense-" + out.Version + "-linux-amd64.tar.gz"
		for _, x := range a.Assets {
			switch x.Name {
			case name:
				out.Package = x.URL
			case name + ".sig":
				out.Signature = x.URL
			}
		}
	}
	if _, ok := numbers(out.Version); !ok {
		return Release{}, errors.New("the answer names no version")
	}
	// What the server says is shown on the admin page as a link.
	if !strings.HasPrefix(out.URL, "https://") || len(out.URL) > 300 {
		out.URL = ""
	}
	if out.Package == "" || out.Signature == "" {
		out.Package, out.Signature = "", ""
	}
	return out, nil
}

// Newer reports whether version there is after here.
func Newer(there, here string) bool { return newer(there, here) }

// numbers splits "1.2.3".
func numbers(v string) ([3]int, bool) {
	var out [3]int
	p := strings.Split(v, ".")
	if len(p) != 3 {
		return out, false
	}
	for i, s := range p {
		n, err := strconv.Atoi(s)
		if err != nil || n < 0 || n > 1e6 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

func newer(there, here string) bool {
	a, ok1 := numbers(there)
	b, ok2 := numbers(here)
	if !ok1 || !ok2 {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}
