package config

import "testing"

func TestNewOverlap(t *testing.T) {
	with := func(lan2 string) *Config {
		return &Config{Interfaces: []Interface{{ID: "lan", Mode: "static", Address: "192.168.1.1/24"}, {ID: "opt1", Mode: "static", Address: lan2}}}
	}
	apart := with("192.168.2.1/24")
	if err := NewOverlap(apart, apart); err != nil {
		t.Error(err)
	}
	for _, a := range []string{"192.168.1.2/24", "192.168.1.200/25", "192.168.0.1/16"} {
		if NewOverlap(apart, with(a)) == nil {
			t.Error("let through:", a)
		}
	}
	if err := NewOverlap(with("192.168.1.2/24"), with("192.168.1.3/24")); err != nil {
		t.Error("one that is there already must not stop other changes:", err)
	}
	off := with("192.168.1.2/24")
	off.Interfaces[1].Disabled = true
	if err := NewOverlap(apart, off); err != nil {
		t.Error("disabled:", err)
	}
}
