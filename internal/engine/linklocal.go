package engine

import (
	"net"
	"os"

	"aisense/internal/config"
)

// linkLocal gives a card its own IPv6 address (fe80::) back when it had none
// in its former role, as in a bridge or below PPPoE. The kernel makes one only
// when the card comes up or when this setting is written; systemd-networkd
// changes the setting in a third way that makes none.
func (e *Engine) linkLocal(c *config.Config) {
	if e.paths.Networkd == "" {
		return
	}
	for _, i := range c.Interfaces {
		if i.Disabled || i.Mode == "external" || i.Mode == "pppoe" {
			continue
		}
		d, err := net.InterfaceByName(i.Device)
		if err != nil || d.Flags&net.FlagUp == 0 {
			continue
		}
		has := false
		l, _ := d.Addrs()
		for _, a := range l {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() == nil && n.IP.IsLinkLocalUnicast() {
				has = true
			}
		}
		if f := "/proc/sys/net/ipv6/conf/" + i.Device + "/addr_gen_mode"; !has {
			for _, v := range []string{"1", "0"} { // none, then from the MAC
				e.logIf(os.WriteFile(f, []byte(v), 0o644))
			}
		}
	}
}
