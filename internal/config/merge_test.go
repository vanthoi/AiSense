package config

import (
	"slices"
	"strings"
	"testing"
)

func TestMerge(t *testing.T) {
	alias := func(n, v string) Alias { return Alias{Name: n, Type: "address", Values: []string{v}} }
	base := &Config{Aliases: []Alias{alias("kept", "1.1.1.1"), alias("removed_here", "2.2.2.2"), alias("removed_there", "3.3.3.3"), alias("edited_there", "4.4.4.4")}}
	mine := &Config{Aliases: []Alias{alias("kept", "1.1.1.1"), alias("removed_there", "3.3.3.3"), alias("edited_there", "4.4.4.4"), alias("new_here", "5.5.5.5"), alias("taken", "6.6.6.6")}}
	theirs := &Config{Aliases: []Alias{alias("kept", "1.1.1.1"), alias("removed_here", "2.2.2.2"), alias("edited_there", "9.9.9.9"), alias("new_there", "7.7.7.7"), alias("taken", "8.8.8.8")}}
	items, err := Items("", base)
	if err != nil {
		t.Fatal(err)
	}
	m := &Merger{Base: items}
	var got Config
	if err := m.Add("", mine, theirs, &got); err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, a := range got.Aliases {
		names = append(names, a.Name+"="+a.Values[0])
	}
	want := []string{"kept=1.1.1.1", "removed_there=3.3.3.3", "edited_there=4.4.4.4", "new_here=5.5.5.5", "taken=6.6.6.6", "new_there=7.7.7.7"}
	if !slices.Equal(names, want) {
		t.Errorf("merged: %v", names)
	}
	if !slices.Equal(m.Added, []string{"aliases: new_there"}) {
		t.Errorf("added: %v", m.Added)
	}
	var asked []string
	for _, q := range m.Questions {
		asked = append(asked, q.Kind+" "+q.Label)
	}
	if want := []string{"changed aliases: edited_there", "changed aliases: taken", "removed aliases: removed_there"}; !slices.Equal(asked, want) {
		t.Errorf("asked: %v", asked)
	}
	if m.Open() != 3 {
		t.Errorf("open: %d", m.Open())
	}
	// With the answers, what is there is taken where it was chosen.
	answers := map[string]bool{}
	for _, q := range m.Questions {
		answers[q.Key] = q.Label != "aliases: taken"
	}
	m = &Merger{Base: items, Theirs: answers}
	var chosen Config
	if err := m.Add("", mine, theirs, &chosen); err != nil {
		t.Fatal(err)
	}
	names = nil
	for _, a := range chosen.Aliases {
		names = append(names, a.Name+"="+a.Values[0])
	}
	if want := []string{"kept=1.1.1.1", "edited_there=9.9.9.9", "new_here=5.5.5.5", "taken=6.6.6.6", "new_there=7.7.7.7"}; !slices.Equal(names, want) || m.Open() != 0 {
		t.Errorf("with answers: %v, open %d", names, m.Open())
	}
}

func TestFollowSite(t *testing.T) {
	alias := func(n, v string) Alias { return Alias{Name: n, Type: "address", Values: []string{v}} }
	rule := func(id, iface string, shared bool) Rule {
		return Rule{ID: id, Enabled: true, Interface: iface, Action: "block", Proto: "any", Src: "any", Dst: "any", Description: id, Shared: shared}
	}
	source := &Config{Aliases: []Alias{alias("a", "1.1.1.1"), alias("b", "2.2.2.2"), alias("used", "3.3.3.3")},
		Rules: []Rule{rule("s1", "lan", true), rule("private", "lan", false), rule("s2", "lan", true), rule("elsewhere", "opt9", true)}}
	here := &Config{Interfaces: []Interface{{ID: "lan"}}, Aliases: []Alias{alias("mine", "9.9.9.9")}, Rules: []Rule{{ID: "local", Enabled: true, Interface: "lan", Action: "block", Proto: "any", Src: "any", Dst: "self", Description: "local"}}}
	var base map[string][]byte
	follow := func(parts []string, answers map[string]bool) (*Merger, []string) {
		got, skipped := here.Fit(source.SiteContent(parts), parts)
		m := &Merger{Base: base, Theirs: answers}
		next, err := here.FollowSite(got, parts, m)
		if err != nil {
			t.Fatal(err)
		}
		here = next
		if base, err = SiteItems(got); err != nil {
			t.Fatal(err)
		}
		return m, skipped
	}
	state := func() (out []string) {
		for _, a := range here.Aliases {
			out = append(out, a.Name+"="+a.Values[0])
		}
		for _, r := range here.Rules {
			out = append(out, r.ID)
		}
		return out
	}
	m, skipped := follow([]string{"aliases", "rules"}, nil)
	if want := []string{"mine=9.9.9.9", "a=1.1.1.1", "b=2.2.2.2", "used=3.3.3.3", "s1", "s2", "local"}; !slices.Equal(state(), want) || len(m.Questions) != 0 || len(skipped) != 1 {
		t.Fatalf("first: %v, asked %v, skipped %v", state(), m.Questions, skipped)
	}
	// Changed and removed at the source: followed without a question.
	source.Aliases = []Alias{alias("a", "4.4.4.4"), alias("used", "3.3.3.3")}
	source.Rules = []Rule{rule("s2", "lan", true)}
	m, _ = follow([]string{"aliases", "rules"}, nil)
	if want := []string{"mine=9.9.9.9", "a=4.4.4.4", "used=3.3.3.3", "s2", "local"}; !slices.Equal(state(), want) || len(m.Questions) != 0 {
		t.Fatalf("followed: %v, asked %v", state(), m.Questions)
	}
	// Edited here: stays while the source does not touch it, asked when it does.
	here.Aliases[1].Values = []string{"5.5.5.5"}
	if m, _ = follow([]string{"aliases", "rules"}, nil); len(m.Questions) != 0 || state()[1] != "a=5.5.5.5" {
		t.Fatalf("an edit here: %v %v", state(), m.Questions)
	}
}

func TestFollowSiteNetworks(t *testing.T) {
	lan := func(addr, start, end, fixed string) Interface {
		return Interface{ID: "lan", Name: "LAN", Type: "lan", Mode: "static", Address: addr, DHCP: DHCP{Enabled: true, Start: start, End: end, Static: []StaticLease{{MAC: "00:00:00:00:00:01", IP: fixed, Name: "printer"}}}}
	}
	source := &Config{Interfaces: []Interface{lan("192.168.5.1/24", "192.168.5.100", "192.168.5.200", "192.168.5.10")},
		PortForwards: []PortForward{{ID: "f", Interface: "wan", Target: "192.168.5.10", Description: "cam"}}}
	parts := []string{"dhcp", "nat"}
	// Another network: the same places in it.
	here := &Config{Interfaces: []Interface{{ID: "wan", Type: "wan"}, lan("192.168.7.1/24", "192.168.7.50", "192.168.7.60", "192.168.7.9")}}
	got, skipped := here.Fit(source.SiteContent(parts), parts)
	m := &Merger{}
	next, err := here.FollowSite(got, parts, m)
	if err != nil || len(skipped) != 0 {
		t.Fatal(err, skipped)
	}
	d := next.Iface("lan").DHCP
	if next.Iface("lan").Address != "192.168.7.1/24" || d.Start != "192.168.7.100" || d.End != "192.168.7.200" || next.PortForwards[0].Target != "192.168.7.10" {
		t.Errorf("moved: %+v %+v", d, next.PortForwards)
	}
	// The source's fixed address has the MAC of the one here: it takes its place.
	if len(m.Questions) != 1 || m.Questions[0].Kind != "changed" {
		t.Errorf("asked: %+v", m.Questions)
	}
	// Declined changes are not made.
	decline := map[string]bool{}
	for _, c := range m.Changes {
		decline[c.Key] = true
	}
	if next, err = here.FollowSite(got, parts, &Merger{Decline: decline}); err != nil || next.Iface("lan").DHCP.Start != "192.168.7.50" || len(next.PortForwards) != 0 {
		t.Errorf("declined: %v %+v", err, next.Iface("lan").DHCP)
	}
	// The LAN address is taken, unless the source is reached through it.
	parts = []string{"lan"}
	here.Site.Source = "192.168.5.1"
	got, skipped = here.Fit(source.SiteContent(parts), parts)
	if next, err = here.FollowSite(got, parts, &Merger{}); err != nil || len(skipped) != 1 || next.Iface("lan").Address != "192.168.7.1/24" {
		t.Fatalf("cut the way to the source: %v %v", err, skipped)
	}
	here.Site.Source = "10.8.0.1"
	got, _ = here.Fit(source.SiteContent(parts), parts)
	if next, err = here.FollowSite(got, parts, &Merger{}); err != nil || next.Iface("lan").Address != "192.168.5.1/24" {
		t.Fatalf("the address: %v %v", err, next.Iface("lan").Address)
	}
}

func TestMergeTwoAddressesOnOnePort(t *testing.T) {
	two := []VirtualIP{{Interface: "wan", Address: "203.0.113.2/32"}, {Interface: "wan", Address: "203.0.113.3/32"}}
	have, err := Items("", &Config{VirtualIPs: two, DNS: DNS{Domains: []Forward{{Domain: "corp", IP: "10.0.0.1"}, {Domain: "corp", IP: "10.0.0.2"}}}})
	if err != nil {
		t.Fatal(err)
	}
	ips, domains := 0, 0
	for k := range have {
		if strings.HasPrefix(k, "virtual_ips/") {
			ips++
		}
		if strings.HasPrefix(k, "dns/domains/") {
			domains++
		}
	}
	if ips != 2 || domains != 2 {
		t.Fatalf("addresses %d, domains %d: %v", ips, domains, have)
	}
}
