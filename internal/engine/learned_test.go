package engine

import (
	"slices"
	"testing"
)

func TestLearnedAddresses(t *testing.T) {
	got := addresses([]byte(`{"nftables":[{"metainfo":{}},{"set":{"elem":[{"elem":{"val":"203.0.113.5","expires":9}},"2001:db8::1",{"prefix":{}},"nonsense"]}}]}`))
	if !slices.Equal(got, []string{"203.0.113.5", "2001:db8::1"}) {
		t.Fatal(got)
	}
}
