package config

import "testing"

func TestMovedList(t *testing.T) {
	c, err := Parse([]byte(`{"blocklists":{"lists":[{"id":"a","url":"https://raw.githubusercontent.com/hagezi/dns-blocklists/main/wildcard/tif.medium-onlydomains.txt"},{"id":"b","url":"https://small.oisd.nl"}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	l := c.Blocklists.Lists
	if l[0].URL != "https://gitlab.com/hagezi/mirror/-/raw/main/dns-blocklists/wildcard/tif.medium-onlydomains.txt" || l[1].URL != "https://small.oisd.nl" {
		t.Fatal(l[0].URL, l[1].URL)
	}
}
