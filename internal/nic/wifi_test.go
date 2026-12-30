package nic

import (
	"maps"
	"os"
	"strings"
	"testing"
)

func TestParseRadio(t *testing.T) {
	r := parseRadio("Wiphy phy0\n\tSupported interface modes:\n\t\t * managed\n\t\t * AP\n\tBand 1:\n\t\tCapabilities: 0x107e\n\t\tHE Iftypes: managed\n\t\tFrequencies:\n\t\t\t* 2412.0 MHz [1] (23.0 dBm)\n" +
		"\tBand 2:\n\t\tVHT Capabilities (0x038004fa):\n\t\tHE Iftypes: AP, P2P-GO\n\t\tFrequencies:\n\t\t\t* 5180 MHz [36] (23.0 dBm)\n\t\t\t* 5955 MHz [x]\n" +
		"\tBand 4:\n\t\tHE Iftypes: AP\n\t\tEHT Iftypes: AP\n\t\tFrequencies:\n\t\t\t* 5955.0 MHz [1] (disabled)\n\tBand 5:\n\t\tFrequencies:\n\t\t\t* 902.0 MHz\n\tSupported commands:\n\t\t * start_ap\n")
	if !r.AP || !maps.Equal(r.Bands, map[string]int{"2.4": 4, "5": 6, "6": 7}) {
		t.Errorf("%+v", r)
	}
	if r := parseRadio("Wiphy phy1\n\tSupported interface modes:\n\t\t * managed\n"); r.AP {
		t.Error("this card cannot be an access point")
	}
}

// The real report of a card, as iw 6.17 prints it.
func TestRealRadio(t *testing.T) {
	b, err := os.ReadFile("testdata/iw-phy.txt")
	if err != nil {
		t.Fatal(err)
	}
	name, _, _ := strings.Cut(strings.TrimPrefix(string(b), "Wiphy "), "\n")
	if r := findRadio(string(b), name); r == nil || !r.AP || !maps.Equal(r.Bands, map[string]int{"2.4": 7, "5": 7, "6": 7}) {
		t.Errorf("%+v", r)
	}
}
