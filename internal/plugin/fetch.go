package plugin

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"runtime"
	"strings"
	"syscall"
	"time"
)

type fetcher struct {
	client *http.Client
	github string // API base
}

var cgnat = netip.MustParsePrefix("100.64.0.0/10")

// newFetcher only connects to public addresses over HTTPS, so an address typed
// by the admin, or a redirect, cannot reach services inside the network.
func newFetcher() fetcher {
	d := &net.Dialer{Timeout: 10 * time.Second, Control: func(_, address string, _ syscall.RawConn) error {
		ap, err := netip.ParseAddrPort(address)
		if err != nil {
			return err
		}
		if a := ap.Addr().Unmap(); !a.IsGlobalUnicast() || a.IsPrivate() || cgnat.Contains(a) {
			return errors.New("this address is inside the internal network")
		}
		return nil
	}}
	return fetcher{github: "https://api.github.com", client: &http.Client{
		Transport: &http.Transport{DialContext: d.DialContext, TLSHandshakeTimeout: 10 * time.Second, ResponseHeaderTimeout: 20 * time.Second},
		CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if r.URL.Scheme != "https" || len(via) > 5 {
				return errors.New("unsafe redirect")
			}
			return nil
		}}}
}

func (f fetcher) get(ctx context.Context, u string, limit int64) ([]byte, error) {
	r, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, err
	}
	r.Header.Set("User-Agent", "aisense")
	resp, err := f.client.Do(r)
	if err != nil {
		return nil, fmt.Errorf("download failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, httpStatus(resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("download failed: %w", err)
	}
	if int64(len(b)) > limit {
		return nil, fmt.Errorf("the file is larger than %d MB", limit>>20)
	}
	return b, nil
}

type httpStatus int

func (s httpStatus) Error() string {
	switch s {
	case 404:
		return "address not found (404)"
	case 403, 429:
		return "the server refused or limited downloads, try again later"
	}
	return fmt.Sprintf("the server returned error %d", int(s))
}

type release struct {
	Assets []struct {
		Name   string `json:"name"`
		URL    string `json:"browser_download_url"`
		Digest string `json:"digest"`
	} `json:"assets"`
}

// fetch downloads the plugin at source: a GitHub repository or release page,
// or a direct HTTPS link. verified reports whether a checksum published
// separately from the file matched.
func (f fetcher) fetch(ctx context.Context, source string) (archive []byte, from string, verified bool, err error) {
	if !strings.Contains(source, "://") {
		source = "https://" + source
	}
	u, err := url.Parse(source)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
		return nil, "", false, errors.New("the address must start with https://")
	}
	from, digest := u.String(), ""
	if strings.EqualFold(u.Host, "github.com") && !strings.Contains(u.Path, "/releases/download/") {
		if from, digest, err = f.release(ctx, u); err != nil {
			return nil, "", false, err
		}
	}
	if archive, err = f.get(ctx, from, MaxArchive); err != nil {
		return nil, "", false, err
	}
	if digest == "" {
		b, err := f.get(ctx, from+".sha256", 4096)
		var st httpStatus
		if err != nil && !errors.As(err, &st) {
			return nil, "", false, err
		}
		if w := strings.Fields(string(b)); err == nil && len(w) > 0 && len(w[0]) == 64 {
			digest = strings.ToLower(w[0])
		}
	}
	if digest != "" && digest != sum(archive) {
		return nil, "", false, errors.New("the SHA-256 checksum does not match: the file is damaged or was changed")
	}
	return archive, from, digest != "", nil
}

func sum(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

// release finds the package among a GitHub release's files.
func (f fetcher) release(ctx context.Context, u *url.URL) (link, digest string, err error) {
	p := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(p) < 2 {
		return "", "", errors.New("the GitHub address must look like github.com/owner/project")
	}
	api := f.github + "/repos/" + url.PathEscape(p[0]) + "/" + url.PathEscape(strings.TrimSuffix(p[1], ".git")) + "/releases/"
	switch {
	case len(p) == 5 && p[2] == "releases" && p[3] == "tag":
		api += "tags/" + url.PathEscape(p[4])
	case len(p) == 2, len(p) == 3 && p[2] == "releases", len(p) == 4 && p[2] == "releases" && p[3] == "latest":
		api += "latest"
	default:
		return "", "", errors.New("use the address of a GitHub project or release page")
	}
	b, err := f.get(ctx, api, 4<<20)
	if errors.Is(err, httpStatus(404)) {
		return "", "", errors.New("this GitHub project does not exist, is private, or has no release yet")
	}
	if err != nil {
		return "", "", err
	}
	var r release
	if err := json.Unmarshal(b, &r); err != nil {
		return "", "", errors.New("GitHub's answer has an unexpected format")
	}
	var fit []int
	for i, a := range r.Assets {
		if !strings.HasSuffix(a.Name, Extension) {
			continue
		}
		base := strings.TrimSuffix(a.Name, Extension)
		if strings.HasSuffix(base, "-linux-"+runtime.GOARCH) { // built for this machine
			fit = []int{i}
			break
		}
		if !strings.Contains(base, "-linux-") {
			fit = append(fit, i)
		}
	}
	if len(fit) != 1 {
		return "", "", fmt.Errorf("the release must have exactly one *%s file that fits this machine, found %d", Extension, len(fit))
	}
	a := r.Assets[fit[0]]
	d, ok := strings.CutPrefix(a.Digest, "sha256:")
	if !ok {
		d = ""
	}
	return a.URL, d, nil
}
