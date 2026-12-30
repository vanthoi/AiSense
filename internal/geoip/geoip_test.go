package geoip

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"testing"
	"time"
)

func archive(t *testing.T) []byte {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for name, s := range map[string]string{
		"GeoLite2-Country-CSV_1/GeoLite2-Country-Locations-en.csv": "geoname_id,locale_code,continent_code,continent_name,country_iso_code,country_name\n1,en,AS,Asia,VN,Vietnam\n2,en,NA,North America,US,United States\n",
		"GeoLite2-Country-CSV_1/GeoLite2-Country-Blocks-IPv4.csv":  "network,geoname_id,registered_country_geoname_id,represented_country_geoname_id\n9.9.9.0/24,2,2,\n1.52.0.0/14,1,1,\n5.5.5.0/24,,1,\n6.6.6.0/24,,,\n",
		"GeoLite2-Country-CSV_1/GeoLite2-Country-Blocks-IPv6.csv":  "network,geoname_id,registered_country_geoname_id,represented_country_geoname_id\n2001:ee0::/32,1,1,\n",
	} {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(s))
	}
	z.Close()
	return b.Bytes()
}

func TestStore(t *testing.T) {
	s := New(t.TempDir())
	calls, fail := 0, error(nil)
	s.Get = func(context.Context, string, string) ([]byte, error) { calls++; return archive(t), fail }
	now := time.Now()
	ctx := context.Background()
	s.Refresh(ctx, "", "", now)
	s.Refresh(ctx, "1", "key", now)
	s.Refresh(ctx, "1", "key", now.Add(time.Hour))
	if calls != 1 || s.State().Count != 4 {
		t.Fatal(calls, s.State())
	}
	for ip, cc := range map[string]string{"1.55.255.255": "VN", "1.56.0.0": "", "9.9.9.9": "US", "9.9.10.1": "", "5.5.5.5": "VN", "6.6.6.6": "", "2001:ee0:4fc4::1": "VN", "2001:ee1::1": "", "::ffff:9.9.9.9": "US", "0.0.0.1": "", "x": ""} {
		if got := s.Country(ip); got != cc {
			t.Errorf("%s: %q", ip, got)
		}
	}
	if New(s.Dir).Country("9.9.9.9") != "US" {
		t.Error("copy not read")
	}
	fail = errors.New("no")
	s.Refresh(ctx, "1", "other", now) // a new key is tried at once
	if calls != 2 || s.State().Error == "" || s.Country("9.9.9.9") != "US" {
		t.Error(calls, s.State())
	}
	s.Refresh(ctx, "1", "other", now.Add(time.Hour))
	if calls != 2 {
		t.Error("asked again too soon")
	}
}
