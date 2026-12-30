package plugin

import (
	"fmt"
	"maps"
	"path/filepath"
)

// Backup is an installed plugin with its settings, readable passwords included.
type Backup struct {
	Name    string            `json:"name"`
	Source  string            `json:"source"`
	Enabled bool              `json:"enabled"`
	Values  map[string]string `json:"values"`
	Archive []byte            `json:"archive"`
}

const maxBackup = 64 << 20

// Backup returns every plugin. Data that plugins stored themselves is not included.
func (m *Manager) Backup() ([]Backup, error) {
	m.op.Lock()
	defer m.op.Unlock()
	out, size := []Backup{}, 0
	for _, p := range m.list() {
		_, b, _, err := Pack(filepath.Join(m.Dir, p.Manifest.ID), "")
		if err != nil {
			return nil, fmt.Errorf("plugin %s: %w", p.Manifest.ID, err)
		}
		if size += len(b); size > maxBackup {
			return nil, fmt.Errorf("the plugins are too large to back up (more than %d MB)", maxBackup>>20)
		}
		m.mu.Lock()
		out = append(out, Backup{p.Manifest.Name, p.Source, p.Enabled, maps.Clone(p.Values), b})
		m.mu.Unlock()
	}
	return out, nil
}

// Restore installs one plugin from a backup with its settings.
func (m *Manager) Restore(b Backup, packages func([]string) error) error {
	p, err := m.preview(b.Archive, b.Source, "", false)
	if err != nil {
		return err
	}
	if err := m.Install(p.Token, packages); err != nil {
		return err
	}
	if err := m.SetValues(p.Manifest.ID, b.Values); err != nil {
		return err
	}
	if !b.Enabled {
		return m.SetEnabled(p.Manifest.ID, false)
	}
	return nil
}
