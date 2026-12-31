package engine

import (
	"strings"
	"testing"
)

func TestWhoChangedTheRules(t *testing.T) {
	e := &Engine{}
	look := make(chan struct{}, 1)
	e.follow(strings.NewReader(`add rule inet aisense forward tcp dport 22 accept
# new generation 4 by process 999999999 (nft)
add element inet aisense g_ban_scan { 203.0.113.9 timeout 1h }
# new generation 5 by process 2 (other)
add rule ip docker c accept
add table inet aisense_block
# new generation 6 by process 3 (dockerd)
`), look)
	if who := e.changer.Load(); who == nil || *who != "program nft, process 999999999" || len(look) != 1 {
		t.Fatal(who, len(look))
	}
	for line, want := range map[string]bool{
		"delete table inet aisense":                          true,
		"add element inet aisense trusted { 10.0.0.1 }":      true,
		"delete element inet aisense g_ban_hand { 1.2.3.4 }": false,
		"add rule inet other c drop":                         false,
	} {
		if touches(line) != want {
			t.Error(line)
		}
	}
}
