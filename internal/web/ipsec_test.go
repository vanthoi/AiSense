package web

import "testing"

func TestParseSAs(t *testing.T) {
	l := parseSAs("list-sa event {t-a {uniqueid=1 version=2 state=ESTABLISHED local-host=203.0.113.2 remote-host=203.0.113.9 established=12 child-sas {net0-1 {name=net0 state=INSTALLED bytes-in=10 bytes-out=20 local-ts=[192.168.1.0/24] remote-ts=[10.0.0.0/24]}}}}\nlist-sa event {mobile {state=ESTABLISHED remote-host=1.2.3.4 remote-eap-id=lan child-sas {}}}\nlist-sas reply {}\n")
	if len(l) != 2 || l[0] != (ipsecSA{Name: "t-a", State: "ESTABLISHED", Remote: "203.0.113.9", Children: 1, In: 10, Out: 20, Seconds: 12}) || l[1].User != "lan" {
		t.Errorf("%+v", l)
	}
}
