package letsencrypt

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"aisense/internal/config"
)

// Tests replace these.
var (
	cloudflareAPI = "https://api.cloudflare.com/client/v4/"
	duckdnsAPI    = "https://www.duckdns.org/update"
)

func fetch(r *http.Request) ([]byte, error) {
	r.Header.Set("User-Agent", "AiSense certificate")
	a, err := client.Do(r)
	if err != nil {
		var u *url.Error
		if errors.As(err, &u) { // its text has the URL, which may hold a token
			err = u.Err
		}
		return nil, err
	}
	defer a.Body.Close()
	b, err := io.ReadAll(io.LimitReader(a.Body, 1<<20))
	if err == nil && a.StatusCode >= 300 {
		err = fmt.Errorf("the DNS provider answered %s", a.Status)
	}
	return b, err
}

// record publishes the TXT record name with value and returns what removes it.
func record(ctx context.Context, a config.ACME, name, value string) (func(context.Context) error, error) {
	switch a.Provider {
	case "cloudflare":
		call := func(ctx context.Context, method, path string, body, out any) error {
			var rd io.Reader
			if body != nil {
				b, _ := json.Marshal(body)
				rd = bytes.NewReader(b)
			}
			r, err := http.NewRequestWithContext(ctx, method, cloudflareAPI+path, rd)
			if err != nil {
				return err
			}
			r.Header.Set("Authorization", "Bearer "+a.Token)
			r.Header.Set("Content-Type", "application/json")
			b, err := fetch(r)
			if err != nil {
				return err
			}
			return json.Unmarshal(b, &struct{ Result any }{out})
		}
		type item struct{ ID string }
		var zones []item
		if err := call(ctx, "GET", "zones?name="+url.QueryEscape(a.Zone), nil, &zones); err != nil {
			return nil, err
		}
		if len(zones) == 0 {
			return nil, errors.New("the token does not see this domain")
		}
		base := "zones/" + url.PathEscape(zones[0].ID) + "/dns_records"
		var made item
		if err := call(ctx, "POST", base, map[string]any{"type": "TXT", "name": name, "content": `"` + value + `"`, "ttl": 60}, &made); err != nil {
			return nil, err
		}
		return func(ctx context.Context) error {
			var any any
			return call(ctx, "DELETE", base+"/"+url.PathEscape(made.ID), nil, &any)
		}, nil
	case "duckdns":
		labels := strings.Split(strings.TrimSuffix(strings.TrimPrefix(name, "_acme-challenge."), ".duckdns.org"), ".")
		do := func(ctx context.Context, clear bool) error {
			q := url.Values{"domains": {labels[len(labels)-1]}, "token": {a.Token}, "txt": {value}}
			if clear {
				q.Set("clear", "true")
			}
			r, err := http.NewRequestWithContext(ctx, "GET", duckdnsAPI+"?"+q.Encode(), nil)
			if err != nil {
				return err
			}
			b, err := fetch(r)
			if err == nil && !strings.HasPrefix(string(b), "OK") {
				err = errors.New("DuckDNS refused: check the name and the token")
			}
			return err
		}
		return func(ctx context.Context) error { return do(ctx, true) }, do(ctx, false)
	case "custom":
		do := func(ctx context.Context, action string) error {
			u := strings.NewReplacer("{action}", action, "{name}", url.QueryEscape(name), "{value}", url.QueryEscape(value), "{token}", url.QueryEscape(a.Token)).Replace(a.URL)
			r, err := http.NewRequestWithContext(ctx, "GET", u, nil)
			if err != nil {
				return errors.New("the address of the DNS provider is not usable")
			}
			_, err = fetch(r)
			return err
		}
		return func(ctx context.Context) error { return do(ctx, "clear") }, do(ctx, "set")
	}
	return nil, errors.New("there is no such DNS provider")
}
