package deps

import "testing"

func TestDriverUnknownIsNotMissing(t *testing.T) {
	defer func(s, l string) { sysModules, libModules = s, l }(sysModules, libModules)
	sysModules, libModules = t.TempDir()+"/", t.TempDir()+"/hidden/"
	if !driver("aisense_no_such") {
		t.Fatal("cannot look, yet reported missing")
	}
}
