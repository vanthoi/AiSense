package compile

import (
	"encoding/json"
	"strings"
	"testing"

	"aisense/internal/config"
)

// Everything the firewall lets in by itself is told to the person.
func TestAutomaticRulesAreListed(t *testing.T) {
	var c config.Config
	if err := json.Unmarshal([]byte(rich), &c); err != nil {
		t.Fatal(err)
	}
	c.Normalize()
	rs, err := Nftables(&c, nil)
	if err != nil {
		t.Fatal(err)
	}
	why := map[string]int{}
	for _, a := range Automatic(rs) {
		why[a.Why]++
		if a.Why == "other" {
			t.Log("not named:", a.Line)
		}
	}
	for _, k := range []string{"admin", "dns", "dhcp", "provider", "upnp", "forward"} {
		if why[k] == 0 {
			t.Error("missing", k, why)
		}
	}
	// Each accept of the chain to this machine, but answers and jumps, has its row.
	body := rs[strings.Index(rs, "chain input {"):]
	body = body[:strings.Index(body, "\n\t}")]
	want := 0
	for _, l := range strings.Split(body, "\n") {
		if strings.Contains(l, "accept") && !strings.Contains(l, "policy") && !strings.Contains(l, "ct state") && !strings.Contains(l, `"lo"`) {
			want++
		}
	}
	got := 0
	for _, a := range Automatic(rs) {
		if a.Where == "in" && a.Action == "pass" {
			got++
		}
	}
	if got != want {
		t.Errorf("%d rows for %d rules", got, want)
	}
}
