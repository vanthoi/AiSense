package compile

import (
	"slices"
	"testing"

	"aisense/internal/config"
)

func TestRuleFamily(t *testing.T) {
	g := &gen{c: &config.Config{}}
	for _, x := range []struct {
		r    config.Rule
		want []string
	}{
		{config.Rule{Proto: "tcp", Src: "any", Dst: "self", DstPort: "22"}, []string{"fib daddr type local meta l4proto tcp th dport { 22 }"}},
		{config.Rule{Proto: "tcp", Src: "any", Dst: "self", DstPort: "22", Family: "4"}, []string{"meta nfproto ipv4 fib daddr type local meta l4proto tcp th dport { 22 }"}},
		{config.Rule{Proto: "icmp", Src: "any", Dst: "any", Family: "6"}, []string{"meta nfproto ipv6 meta l4proto ipv6-icmp"}},
		{config.Rule{Proto: "any", Src: "192.0.2.1", Dst: "any", Family: "6"}, nil},
	} {
		if got := g.ruleMatches(x.r); !slices.Equal(got, x.want) {
			t.Errorf("%+v: %q", x.r, got)
		}
	}
}
