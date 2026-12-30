package config

import "testing"

// A card that only carries VLANs keeps the name the machine gave it.
func TestCardDevice(t *testing.T) {
	for d, want := range map[string]bool{"port1": true, "enp5s0f0": true, "ens162": true, "lo": false, "": false, "a b": false, VPNDevice: false} {
		if cardDevice(d) != want {
			t.Errorf("%q: %v", d, !want)
		}
	}
}
