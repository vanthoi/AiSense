package web

import (
	"context"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strconv"
	"testing"

	"aisense/internal/config"
	"aisense/internal/secret"
	"aisense/internal/users"
)

func TestCopyToSecondary(t *testing.T) {
	pairOf := func(role, lan string) *box {
		return machine(t, append(append([]config.Interface{}, two...),
			config.Interface{ID: "opt1", Name: "SYNC", Device: "opt1", MAC: "00:0c:29:00:00:03", Type: "lan", Mode: "static", Address: "127.0.0.2/8"}),
			func(c *config.Config) {
				c.Hostname = role
				c.Interfaces[1].Address = lan
				c.HA = config.HA{Enabled: true, Role: role, Interface: "opt1", Peer: "127.0.0.1",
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

	// The other one is reached on its own port, with a key of its own.
	secret.Use(make([]byte, 32))
	t.Cleanup(func() { secret.Use(nil) })
	first.srv.SeenFile = filepath.Join(t.TempDir(), "alerts-seen")
	second.srv.SeenFile = filepath.Join(t.TempDir(), "alerts-seen")
	conf, err := second.srv.pairTLS()
	if err != nil {
		t.Fatal(err)
	}
	peer := httptest.NewUnstartedServer(second.srv.pairHandler())
	peer.TLS = conf
	peer.StartTLS()
	defer peer.Close()
	at, _ := url.Parse(peer.URL)
	first.srv.PeerPort, _ = strconv.Atoi(at.Port())
	ctx := context.Background()

	c, err := first.srv.Eng.Confirmed()
	if err != nil {
		t.Fatal(err)
	}
	c.HA.Copy = []string{"aliases", "dns", "users"}
	c.Aliases = []config.Alias{{Name: "servers", Type: "address", Values: []string{"192.168.1.10"}}}
	c.DNS.Upstreams = []string{"9.9.9.9"}
	var sent, theirs []byte
	copyNow := func() error {
		s, th, err := first.srv.copyToPeer(ctx, c, sent, theirs)
		if err == nil {
			sent, theirs = s, th
		}
		return err
	}
	if err := copyNow(); err != errUnpaired {
		t.Fatalf("copied without pairing: %v", err)
	}
	// Paired one way only is not enough.
	c.HA.PeerKey = second.srv.pairCode()
	if err := copyNow(); err == nil {
		t.Fatal("the secondary took a copy from a stranger")
	}
	setKey(t, second, first.srv.pairCode())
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
	when := func() string { at, _ := second.srv.pair.status(); return at.String() }
	before := when()
	if err := copyNow(); err != nil || when() != before {
		t.Errorf("sent again without a change: %v", err)
	}

	// An edit on the secondary that was not applied stays in its draft.
	d := second.srv.Eng.Draft()
	d.Aliases = append(d.Aliases, config.Alias{Name: "unapplied", Type: "address", Values: []string{"192.168.1.11"}})
	if err := second.srv.Eng.SetDraft(d, -1); err != nil {
		t.Fatal(err)
	}
	c.Aliases = append(c.Aliases, config.Alias{Name: "printers", Type: "address", Values: []string{"192.168.1.12"}})
	if err := copyNow(); err != nil {
		t.Fatal(err)
	}
	got, _ = second.srv.Eng.Confirmed()
	if draft := second.srv.Eng.Draft(); len(got.Aliases) != 2 || len(draft.Aliases) != 2 || draft.Aliases[1].Name != "unapplied" {
		t.Errorf("an unapplied edit was lost: running %+v draft %+v", got.Aliases, draft.Aliases)
	}
	if err := second.srv.Eng.Discard(); err != nil {
		t.Fatal(err)
	}

	// A change made by hand on the secondary stops the copying until the
	// administrator chooses.
	if err := second.srv.Users.Remove("anna"); err != nil {
		t.Fatal(err)
	}
	if err := copyNow(); err != errChangedThere {
		t.Fatalf("written over without asking: %v", err)
	}
	if d := first.srv.pair.different(); len(d) != 1 || d[0] != "users" {
		t.Errorf("differing parts: %v", d)
	}
	if _, ok := second.srv.Users.Get("anna"); ok {
		t.Error("the change on the secondary was undone")
	}
	first.srv.pair.mu.Lock()
	first.srv.pair.overwrite = first.srv.pair.theirs
	first.srv.pair.mu.Unlock()
	if err := copyNow(); err != nil {
		t.Fatal(err)
	}
	if _, ok := second.srv.Users.Get("anna"); !ok || len(first.srv.pair.different()) != 0 {
		t.Error("keeping the primary's settings did not copy them")
	}

	// Each asks the other how it is.
	st, err := first.srv.askPeer(ctx, c)
	if err != nil || st.Master || st.Maintenance {
		t.Errorf("asking the other machine: %+v %v", st, err)
	}
	// Another key than the one paired with is not believed.
	c.HA.PeerKey = first.srv.pairCode()
	if _, err := first.srv.askPeer(ctx, c); err == nil {
		t.Error("a machine with another key was believed")
	}

	// The admin page answers nothing of this.
	b, _ := second.login("admin", "admin-password")
	want(t, "copy on the admin page", 404)(b.do("POST", "ha/sync", nil))
}

// setKey pairs a machine with the holder of a code.
func setKey(t *testing.T, b *box, code string) {
	t.Helper()
	d := b.srv.Eng.Draft()
	d.HA.PeerKey = code
	if err := b.srv.Eng.SetDraft(d, -1); err != nil {
		t.Fatal(err)
	}
	if err := b.srv.Eng.Apply(); err != nil {
		t.Fatal(err)
	}
	if err := b.srv.Eng.Confirm(); err != nil {
		t.Fatal(err)
	}
}
