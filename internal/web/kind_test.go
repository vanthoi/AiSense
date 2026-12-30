package web

import "testing"

func TestGuessKind(t *testing.T) {
	for name, want := range map[string]string{
		"xiaomi-13": "phone", "iPhone-cua-An": "phone", "Xiaomi-Camera": "iot", "esp_1A2B": "iot",
		"Android-TV": "tv", "tivi": "tv", "DESKTOP-4KF2": "computer", "may-ke-toan-pc": "computer", "abc": "other", "EAP320-50-c7": "network", "ArcherC9": "network", "Samsung-Washer": "iot", "zhimi-airp-meb1": "iot", "S22-Ultra": "phone",
	} {
		if got := guessKind(name, "00:11:22:33:44:55", ""); got != want {
			t.Errorf("%s: %s, not %s", name, got, want)
		}
	}
	if got := guessKind("", "da:11:22:33:44:55", ""); got != "phone" {
		t.Errorf("a made-up address: %s", got)
	}
}
