package web

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"aisense/internal/config"
	"aisense/internal/users"
)

func TestCopyToSecondary(t *testing.T) {
	pairOf := func(role, lan string) *box {
		return machine(t, append(append([]config.Interface{}, two...),
			config.Interface{ID: "opt1", Name: "SYNC", Device: "opt1", MAC: "00:0c:29:00:00:03", Type: "lan", Mode: "static", Address: "127.0.0.2/8"}),
			func(c *config.Config) {
				c.Hostname = role
				c.Interfaces[1].Address = lan
				c.HA = config.HA{Enabled: true, Role: role, Interface: "opt1", Peer: "127.0.0.1", Password: "the-pair-password",
					Addresses: []config.SharedAddress{{Interface: "lan", Address: "192.168.1.1/24", Group: 2}}}
			})
	}
	first, second := pairOf("primary", "192.168.1.3/24"), pairOf("secondary", "192.168.1.2/24")
	if err := first.srv.Users.Add(users.User{Name: "anna", Enabled: true, Access: []string{users.WebView}}, "annas-password"); err != nil {
		t.Fatal(err)
	}
	if err := second.srv.Users.Add(users.User{Name: "old", Enabled: true}, "olds-password"); err != nil {
		t.Fatal(err)
	}

	at, _ := url.Parse(second.url)
	c, err := first.srv.Eng.Confirmed()
	if err != nil {
		t.Fatal(err)
	}
	c.Web.Port, _ = strconv.Atoi(at.Port())
	c.HA.Copy = []string{"aliases", "dns", "users"}
	c.Aliases = []config.Alias{{Name: "servers", Type: "address", Values: []string{"192.168.1.10"}}}
	c.DNS.Upstreams = []string{"9.9.9.9"}
	client := &http.Client{Transport: httpClient(second)}
	var sent, theirs []byte
	copyNow := func() error {
		sent, theirs, err = first.srv.copyToPeer(context.Background(), client, c, sent, theirs)
		return err
	}
	if err := copyNow(); err != nil {
		t.Fatal(err)
	}
	got, _ := second.srv.Eng.Confirmed()
	if len(got.Aliases) != 1 || got.DNS.Upstreams[0] != "9.9.9.9" {
		t.Errorf("not copied: %+v %+v", got.Aliases, got.DNS)
	}
	if got.Hostname != "secondary" || got.Interfaces[1].Address != "192.168.1.2/24" || got.HA.Role != "secondary" {
		t.Errorf("what belongs to the machine changed: %s %s %s", got.Hostname, got.Interfaces[1].Address, got.HA.Role)
	}
	if _, ok := second.srv.Users.Get("anna"); !ok {
		t.Error("the account was not copied")
	}
	if _, ok := second.srv.Users.Get("old"); ok {
		t.Error("an account the primary does not have stayed")
	}
	if draft := second.srv.Eng.Draft(); len(draft.Aliases) != 1 {
		t.Error("the draft of the secondary does not show the copy")
	}

	// Nothing changed: nothing is sent. A change on the secondary is put back.
	when := func() string { at, _ := second.srv.pair.status(); return at.String() }
	before := when()
	if err := copyNow(); err != nil || when() != before {
		t.Errorf("sent again without a change: %v", err)
	}
	if err := second.srv.Users.Remove("anna"); err != nil {
		t.Fatal(err)
	}
	if err := copyNow(); err != nil {
		t.Fatal(err)
	}
	if _, ok := second.srv.Users.Get("anna"); !ok {
		t.Error("the change on the secondary was not noticed")
	}

	c.HA.Password, sent = "another-password", nil
	if err := copyNow(); err == nil {
		t.Error("a wrong password was accepted")
	}

	// Each asks the other how it is.
	c.HA.Password = "the-pair-password"
	st, err := first.srv.askPeer(context.Background(), client, c)
	if err != nil || st.Master || st.Maintenance {
		t.Errorf("asking the other machine: %+v %v", st, err)
	}
	c.HA.Password = "yet-another-password"
	if _, err := first.srv.askPeer(context.Background(), client, c); err == nil {
		t.Error("an answer signed with another password was accepted")
	}

	// Only the primary, and only to a secondary.
	a, _ := first.login("admin", "admin-password")
	want(t, "challenge of a primary", 403)(a.do("GET", "ha/challenge", nil))
	want(t, "copy to a primary", 403)(a.do("POST", "ha/sync", nil))
	b, _ := second.login("admin", "admin-password")
	want(t, "made-up copy", 400)(b.do("POST", "ha/sync", map[string]string{}))
}
