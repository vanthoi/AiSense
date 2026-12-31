package engine

// A port that carries VLANs counts their frames as its own. What the interface
// on the port itself moves is counted apart, as pfSense shows it. The counters
// live in a table of their own, so that applying settings does not reset them.

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"aisense/internal/config"
	"aisense/internal/rescue"
	"aisense/internal/sysinfo"
	"aisense/internal/trace"
)

const countTable = "inet aisense_count"

var sysNet = "/sys/class/net"

// carriers are the devices of interfaces that have a VLAN on top.
func carriers(c *config.Config) []string {
	var out []string
	for _, i := range c.Interfaces {
		if i.Disabled {
			continue
		}
		uppers, _ := filepath.Glob(filepath.Join(sysNet, i.Device, "upper_*"))
		for _, u := range uppers {
			b, _ := os.ReadFile(filepath.Join(sysNet, strings.TrimPrefix(filepath.Base(u), "upper_"), "uevent"))
			if strings.Contains(string(b), "DEVTYPE=vlan") {
				out = append(out, i.Device)
				break
			}
		}
	}
	return out
}

func counterName(way, dev string) string {
	return way + "_" + strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			return r
		}
		return '_'
	}, dev)
}

// countScript keeps counters that exist: "add" does not reset them.
func countScript(devs []string) string {
	if len(devs) == 0 {
		return "add table " + countTable + "\ndelete table " + countTable + "\n"
	}
	var b strings.Builder
	b.WriteString("add table " + countTable + "\n")
	for _, w := range [][3]string{{"rx", "prerouting", "iifname"}, {"tx", "postrouting", "oifname"}} {
		b.WriteString("add chain " + countTable + " " + w[0] + " { type filter hook " + w[1] + " priority -450; policy accept; }\n")
		b.WriteString("flush chain " + countTable + " " + w[0] + "\n")
		for _, d := range devs {
			n := counterName(w[0], d)
			b.WriteString("add counter " + countTable + " " + n + "\n")
			b.WriteString("add rule " + countTable + " " + w[0] + " " + w[2] + " \"" + d + "\" counter name \"" + n + "\"\n")
		}
	}
	return b.String()
}

// count sets the counters up when the ports that carry VLANs change. The
// caller holds the lock.
func (e *Engine) countPorts(c *config.Config) {
	devs := carriers(c)
	s := countScript(devs)
	e.ownMu.Lock()
	same := s == e.counting // at the start too: a table left from before is removed
	e.ownMu.Unlock()
	if same {
		return
	}
	if err := e.run(s, "nft", "-f", "-"); err != nil {
		trace.Errorf("counting the traffic of ports with VLANs: %v", err)
		return
	}
	e.ownMu.Lock()
	e.counting, e.ownDevs, e.ownAt = s, devs, time.Time{}
	e.ownMu.Unlock()
}

// OwnTraffic says what each port that carries VLANs moved by itself.
func (e *Engine) OwnTraffic() map[string]sysinfo.Own {
	e.ownMu.Lock()
	defer e.ownMu.Unlock()
	if len(e.ownDevs) == 0 {
		return nil
	}
	if time.Since(e.ownAt) < time.Second {
		return e.own
	}
	ctx, end := context.WithTimeout(context.Background(), 5*time.Second)
	defer end()
	out, _, err := rescue.NFT.Run(ctx, "", "-j", "list", "counters", "table", "inet", "aisense_count")
	if err != nil {
		e.counting = "" // gone: set up again at the next look
		return nil
	}
	e.own, e.ownAt = parseOwn(out, e.ownDevs), time.Now()
	return e.own
}

func parseOwn(b []byte, devs []string) map[string]sysinfo.Own {
	var l struct {
		Nftables []struct {
			Counter *struct {
				Name           string
				Packets, Bytes uint64
			}
		}
	}
	if json.Unmarshal(b, &l) != nil {
		return nil
	}
	by := map[string][2]uint64{}
	for _, x := range l.Nftables {
		if x.Counter != nil {
			by[x.Counter.Name] = [2]uint64{x.Counter.Bytes, x.Counter.Packets}
		}
	}
	m := map[string]sysinfo.Own{}
	for _, d := range devs {
		rx, tx := by[counterName("rx", d)], by[counterName("tx", d)]
		m[d] = sysinfo.Own{RxBytes: rx[0], RxPackets: rx[1], TxBytes: tx[0], TxPackets: tx[1]}
	}
	return m
}
