package web

import (
	"os"
	"path/filepath"
	"testing"
)

func TestVendors(t *testing.T) {
	old := vendorFile
	defer func() { vendorFile, vendorCache.known = old, nil }()
	vendorFile, vendorCache.known = filepath.Join(t.TempDir(), "oui"), nil
	os.WriteFile(vendorFile, []byte("OUI:A09208*\n ID_OUI_FROM_DATABASE=Tuya Smart Inc.\n\nOUI:70B3D5*\n ID_OUI_FROM_DATABASE=IEEE\n\nOUI:70B3D5123*\n ID_OUI_FROM_DATABASE=Small maker\n"), 0o600)
	got := vendors([]string{"a0:92:08:00:00:63", "70:b3:d5:12:30:01", "a2:92:08:00:00:01", "00:00:00:00:00:01"})
	if len(got) != 2 || got["a0:92:08:00:00:63"] != "Tuya Smart Inc." || got["70:b3:d5:12:30:01"] != "Small maker" {
		t.Errorf("%v", got)
	}
	for vendor, want := range map[string]string{"Tuya Smart Inc.": "iot", "Espressif Inc.": "iot", "Apple, Inc.": "phone", "Intel Corporate": "computer", "Acme": "other"} {
		if k := guessKind("wlan0", "a0:92:08:00:00:63", vendor); k != want {
			t.Errorf("%s: %s", vendor, k)
		}
	}
}
