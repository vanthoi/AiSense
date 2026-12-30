package activity

import "maps"

// Kept is what people set here, for a backup. What was measured stays out: it
// is history of this machine and can be large.
type Kept struct {
	Enabled  bool              `json:"enabled"`
	Days     int               `json:"keep_days"`
	UploadMB int               `json:"warn_upload_mb,omitempty"`
	Names    map[string]string `json:"names,omitempty"`
	Kinds    map[string]string `json:"kinds,omitempty"`
	Blocks   []Block           `json:"blocks,omitempty"`
}

// Export gives what a backup takes along.
func (s *Store) Export() *Kept {
	s.mu.Lock()
	defer s.mu.Unlock()
	return &Kept{s.d.Enabled, s.d.Days, s.d.UploadMB, maps.Clone(s.d.Names), maps.Clone(s.d.Kinds), append([]Block(nil), s.d.Blocks...)}
}

// Import puts it back, in place of what was set here; the counts stay.
func (s *Store) Import(k *Kept) error {
	s.mu.Lock()
	s.d.Names, s.d.Kinds, s.d.Blocks = nil, nil, nil
	s.d.Enabled, s.d.UploadMB = k.Enabled, k.UploadMB
	if k.Days >= 1 && k.Days <= 31 {
		s.d.Days = k.Days
	}
	s.dirty = true
	s.mu.Unlock()
	// The same checks as when they were typed in; the first fault is told.
	var fault error
	note := func(err error) {
		if fault == nil {
			fault = err
		}
	}
	for mac, name := range k.Names {
		note(s.SetName(mac, name))
	}
	for mac, kind := range k.Kinds {
		note(s.SetKind(mac, kind))
	}
	for _, b := range k.Blocks {
		note(s.AddBlock(b))
	}
	note(s.save())
	return fault
}
