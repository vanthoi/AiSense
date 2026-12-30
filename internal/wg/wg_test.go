package wg

import "testing"

// The example keys of RFC 7748, section 6.1.
func TestPublicKey(t *testing.T) {
	got, err := PublicKey("dwdtCnMYpX08FsFyUbJmRd9ML4frwJkqsXf7pR25LCo=")
	if err != nil || got != "hSDwCYkwp1R0i33ctD73Wg2/Og0mOBr066SpjqqbTmo=" {
		t.Error(got, err)
	}
	for _, bad := range []string{"", "abc", "AAAA"} {
		if ValidKey(bad) {
			t.Errorf("%q accepted", bad)
		}
	}
	if k := NewPrivateKey(); !ValidKey(k) || k == NewPrivateKey() {
		t.Error("bad new key")
	}
}
