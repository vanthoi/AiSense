// Package sysinfo reads live system state from /proc, /sys and the kernel.
package sysinfo

import (
	"fmt"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"aisense/internal/config"
	"aisense/internal/pppoe"
)

type Iface struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Device    string   `json:"device"`
	Present   bool     `json:"present"`
	Up        bool     `json:"up"`
	Addresses []string `json:"addresses"`
	RxBytes   uint64   `json:"rx_bytes"`
	// Set for a port that carries VLANs: all of the port, while the numbers
	// above are of this interface alone.
	PortRxBytes uint64 `json:"port_rx_bytes,omitempty"`
	PortTxBytes uint64 `json:"port_tx_bytes,omitempty"`
	TxBytes     uint64 `json:"tx_bytes"`
	Problem     string `json:"problem"`
}

type Status struct {
	Time       time.Time `json:"time"`
	Uptime     int64     `json:"uptime"`
	CPU        float64   `json:"cpu"`
	MemTotal   uint64    `json:"mem_total"`
	MemUsed    uint64    `json:"mem_used"`
	States     int       `json:"states"`
	StatesMax  int       `json:"states_max"`
	StatesAuto int       `json:"states_auto"` // what "automatic" means on this machine
	Forwarding bool      `json:"forwarding"`
	Machine    Machine   `json:"machine"`
	Interfaces []Iface   `json:"interfaces"`
}

// Prefixes implements compile.Resolver.
const waiting = "PPPoE connects when there is traffic"

func Prefixes(device string) []netip.Prefix {
	i, err := net.InterfaceByName(device)
	if err != nil {
		return nil
	}
	addrs, _ := i.Addrs()
	var out []netip.Prefix
	for _, a := range addrs {
		if p, err := netip.ParsePrefix(a.String()); err == nil && p.Addr() != pppoe.WaitAddr {
			out = append(out, p)
		}
	}
	return out
}

func readInt(path string) int {
	b, _ := os.ReadFile(path)
	n, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	return n
}

type cpuSampler struct {
	sync.Mutex
	busy, total uint64
	last        float64
}

var cpu cpuSampler

func (c *cpuSampler) sample() float64 {
	c.Lock()
	defer c.Unlock()
	b, _ := os.ReadFile("/proc/stat")
	line, _, _ := strings.Cut(string(b), "\n")
	var total, idle uint64
	for i, f := range strings.Fields(line) {
		if i == 0 || i > 8 { // guest time is already counted in user
			continue
		}
		n, _ := strconv.ParseUint(f, 10, 64)
		total += n
		if i == 4 || i == 5 {
			idle += n
		}
	}
	busy := total - idle
	if total > c.total {
		c.last = 100 * float64(busy-c.busy) / float64(total-c.total)
		c.busy, c.total = busy, total
	}
	return c.last
}

// AutoStates is how many open connections suit a machine with this much memory:
// a full table takes about a twentieth of it. 0 when the memory is not known.
func AutoStates(mem uint64) int {
	if mem == 0 {
		return 0
	}
	n := int(min(max(mem/8192, 65536), 2<<20))
	step := 1
	for n/step >= 100 { // two figures are enough: 940000, not 944198
		step *= 10
	}
	return max(n/step*step, 65536)
}

// MemTotal is the memory of this machine in bytes, 0 when it cannot be read.
func MemTotal() uint64 {
	b, _ := os.ReadFile("/proc/meminfo")
	for _, l := range strings.Split(string(b), "\n") {
		if f := strings.Fields(l); len(f) >= 2 && f[0] == "MemTotal:" {
			n, _ := strconv.ParseUint(f[1], 10, 64)
			return n * 1024
		}
	}
	return 0
}

func Read(c *config.Config) Status {
	s := Status{Time: time.Now(), CPU: cpu.sample(), Machine: ReadMachine()}
	if b, err := os.ReadFile("/proc/uptime"); err == nil {
		f, _ := strconv.ParseFloat(strings.Fields(string(b))[0], 64)
		s.Uptime = int64(f)
	}
	if b, err := os.ReadFile("/proc/meminfo"); err == nil {
		m := map[string]uint64{}
		for _, l := range strings.Split(string(b), "\n") {
			if f := strings.Fields(l); len(f) >= 2 {
				n, _ := strconv.ParseUint(f[1], 10, 64)
				m[f[0]] = n * 1024
			}
		}
		s.MemTotal, s.MemUsed = m["MemTotal:"], m["MemTotal:"]-m["MemAvailable:"]
		s.StatesAuto = AutoStates(s.MemTotal)
	}
	s.States = readInt("/proc/sys/net/netfilter/nf_conntrack_count")
	s.StatesMax = readInt("/proc/sys/net/netfilter/nf_conntrack_max")
	s.Forwarding = readInt("/proc/sys/net/ipv4/ip_forward") == 1
	own := OwnTraffic()
	for _, i := range c.Interfaces {
		x := Iface{ID: i.ID, Name: i.Name, Device: i.Device, Addresses: []string{}}
		if d, err := net.InterfaceByName(i.Device); err != nil {
			x.Problem = "network card not found"
		} else {
			x.Present = true
			x.Up = d.Flags&net.FlagRunning != 0
			// The name is pinned to a MAC; a mismatch means the card was swapped.
			if cur := d.HardwareAddr.String(); i.CloneMAC != "" && i.Mode != "external" && cur == strings.ToLower(i.MAC) {
				x.Problem = fmt.Sprintf("the card still uses its own MAC instead of %s", i.WireMAC())
			} else if i.MAC != "" && cur != i.WireMAC() {
				x.Problem = fmt.Sprintf("MAC %s differs from the assigned MAC %s, choose the card again under Interfaces, Interface assignments", d.HardwareAddr, i.MAC)
			}
			for _, p := range Prefixes(i.L3()) {
				if !p.Addr().IsLinkLocalUnicast() {
					x.Addresses = append(x.Addresses, p.String())
				}
			}
			if i.Mode == "pppoe" && len(x.Addresses) == 0 && x.Problem == "" {
				x.Problem = "PPPoE is not connected"
				if i.PPPoE.OnDemand {
					x.Problem = waiting
				}
			}
			stat := func(f string) uint64 {
				b, _ := os.ReadFile("/sys/class/net/" + i.Device + "/statistics/" + f)
				n, _ := strconv.ParseUint(strings.TrimSpace(string(b)), 10, 64)
				return n
			}
			x.RxBytes, x.TxBytes = stat("rx_bytes"), stat("tx_bytes")
			if o, ok := own[i.Device]; ok {
				x.PortRxBytes, x.PortTxBytes = x.RxBytes, x.TxBytes
				x.RxBytes, x.TxBytes = o.RxBytes, o.TxBytes
			}
			if i.Disabled {
				x.Problem = "Turned off"
			}
		}
		s.Interfaces = append(s.Interfaces, x)
	}
	return s
}

type Lease struct {
	Expires time.Time `json:"expires"`
	MAC     string    `json:"mac"`
	IP      string    `json:"ip"`
	Name    string    `json:"name"`
}

func Leases(path string) []Lease {
	out := []Lease{}
	b, _ := os.ReadFile(path)
	for _, l := range strings.Split(string(b), "\n") {
		if f := strings.Fields(l); len(f) >= 4 {
			t, err := strconv.ParseInt(f[0], 10, 64)
			if err != nil {
				continue
			}
			l := Lease{Expires: time.Unix(t, 0), MAC: f[1], IP: f[2], Name: f[3]}
			if strings.Contains(l.IP, ":") {
				l.MAC = "" // DHCPv6 has another kind of identity
			}
			out = append(out, l)
		}
	}
	return out
}

// Own is what the interface on a port with VLANs moved by itself.
type Own struct{ RxBytes, RxPackets, TxBytes, TxPackets uint64 }

// OwnTraffic is set by the service, which counts it.
var OwnTraffic = func() map[string]Own { return nil }
