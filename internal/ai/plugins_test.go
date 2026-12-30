package ai

import (
	"encoding/json"
	"strings"
	"testing"

	"aisense/internal/plugin"
)

func TestPluginFacts(t *testing.T) {
	b, _ := json.Marshal(pluginFacts([]plugin.View{{Manifest: plugin.Manifest{Name: "n", Settings: []plugin.Setting{{Key: "p", Type: "password"}, {Key: "a", Type: "text"}}},
		Values: map[string]string{"p": "hush", "a": "shown"}}}))
	if strings.Contains(string(b), "hush") || !strings.Contains(string(b), "shown") {
		t.Error(string(b))
	}
}
