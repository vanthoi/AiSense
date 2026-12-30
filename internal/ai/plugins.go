package ai

import "aisense/internal/plugin"

// What the assistant learns of the installed plugins, to tell the admin what to
// set. It has no tool that sets any of it.
func pluginFacts(views []plugin.View) []map[string]any {
	out := []map[string]any{}
	for _, v := range views {
		fields := []map[string]any{}
		for _, s := range v.Manifest.Settings {
			f := map[string]any{"label": s.Label, "type": s.Type, "default": s.Default, "options": s.Options}
			if s.Type != "password" {
				f["now"] = v.Values[s.Key]
			}
			fields = append(fields, f)
		}
		out = append(out, map[string]any{"name": v.Manifest.Name, "about": v.Manifest.Description, "enabled": v.Enabled, "state": v.State, "why_not_running": v.Reason, "settings": fields})
	}
	return out
}
