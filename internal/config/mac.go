package config

import (
	"net"
	"slices"
	"strings"
)

// ParseMACs reads the source of a rule that names machines by the hardware
// address of their network card: one, or several with commas between them.
func ParseMACs(s string) ([]string, bool) {
	var out []string
	for _, x := range strings.Split(s, ",") {
		x = strings.TrimSpace(x)
		m, err := net.ParseMAC(x)
		if err != nil || len(m) != 6 || !strings.ContainsAny(x, ":-") {
			return nil, false
		}
		out = append(out, m.String())
	}
	slices.Sort(out)
	return slices.Compact(out), true
}
