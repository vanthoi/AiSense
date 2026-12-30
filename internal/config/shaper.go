package config

import "fmt"

// Shaping is the speed of the line behind one WAN. Traffic is queued here, a
// little below that speed, where it can be shared out fairly, instead of in the
// modem where one upload makes everything else wait.
type Shaping struct {
	Interface string  `json:"interface"`
	Down      float64 `json:"down,omitempty"` // Mbit/s, 0 leaves that direction alone
	Up        float64 `json:"up,omitempty"`
}

const maxMbit = 100000

func (c *Config) validateShaper() error {
	seen := map[string]bool{}
	for _, s := range c.Shaper {
		i := c.Iface(s.Interface)
		if i == nil || i.Type != "wan" || seen[s.Interface] {
			return fmt.Errorf("bandwidth: %q is not a WAN or is there twice", s.Interface)
		}
		seen[s.Interface] = true
		for _, v := range []float64{s.Down, s.Up} {
			if v != 0 && (v < 0.1 || v > maxMbit) {
				return fmt.Errorf("bandwidth of %s: enter a speed between 0.1 and 100000 Mbit/s, or nothing", i.Name)
			}
		}
	}
	return nil
}
