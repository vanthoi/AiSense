package ai

import "testing"

func TestHideInURL(t *testing.T) {
	for in, want := range map[string]string{
		"https://example.com/ads.txt":         "https://example.com/ads.txt",
		"https://example.com/ads.txt?key=abc": "(set)",
		"https://me:pw@example.com/ads.txt":   "(set)",
		"":                                    "",
	} {
		if got := hideInURL(in, false); got != want {
			t.Error(in, got)
		}
	}
	if hideInURL("https://example.com/update/TOKEN", true) != "(set)" {
		t.Error("path token")
	}
}
