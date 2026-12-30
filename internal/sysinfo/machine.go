package sysinfo

import (
	"os"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

// Machine is what the overview tells about the hardware and system.
type Machine struct {
	Model     string     `json:"model"` // of the computer, "" when it does not say
	CPU       string     `json:"cpu"`
	Cores     int        `json:"cores"`
	System    string     `json:"system"`
	Kernel    string     `json:"kernel"`
	Load      [3]float64 `json:"load"`
	SwapTotal uint64     `json:"swap_total"`
	SwapUsed  uint64     `json:"swap_used"`
	DiskTotal uint64     `json:"disk_total"`
	DiskUsed  uint64     `json:"disk_used"`
	Temp      float64    `json:"temp"` // degrees Celsius, 0 when there is no sensor
}

func text(path string) string {
	b, _ := os.ReadFile(path)
	return strings.TrimSpace(string(b))
}

// field is the value of the first line "key<sep>value".
func field(content, key, sep string) string {
	for _, l := range strings.Split(content, "\n") {
		if k, v, ok := strings.Cut(l, sep); ok && strings.TrimSpace(k) == key {
			return strings.Trim(strings.TrimSpace(v), `"`)
		}
	}
	return ""
}

// swapFiles is the disk space of the swap files in /proc/swaps; a swap
// partition is not part of the file system.
func swapFiles(swaps string) (n uint64) {
	for _, l := range strings.Split(swaps, "\n") {
		if f := strings.Fields(l); len(f) > 2 && f[1] == "file" {
			kb, _ := strconv.ParseUint(f[2], 10, 64)
			n += kb * 1024
		}
	}
	return n
}

// ReadMachine reads what there is; a value that cannot be read stays empty.
func ReadMachine() Machine {
	info := text("/proc/cpuinfo")
	m := Machine{CPU: field(info, "model name", ":"), System: field(text("/etc/os-release"), "PRETTY_NAME", "="), Kernel: text("/proc/sys/kernel/osrelease")}
	for _, l := range strings.Split(info, "\n") {
		if strings.HasPrefix(l, "processor") {
			m.Cores++
		}
	}
	m.Model = strings.TrimSpace(text("/sys/class/dmi/id/sys_vendor") + " " + text("/sys/class/dmi/id/product_name"))
	for i, f := range strings.Fields(text("/proc/loadavg")) {
		if i < 3 {
			m.Load[i], _ = strconv.ParseFloat(f, 64)
		}
	}
	mem := text("/proc/meminfo")
	kb := func(k string) uint64 {
		f := strings.Fields(field(mem, k, ":"))
		if len(f) == 0 {
			return 0
		}
		n, _ := strconv.ParseUint(f[0], 10, 64)
		return n * 1024
	}
	m.SwapTotal, m.SwapUsed = kb("SwapTotal"), kb("SwapTotal")-kb("SwapFree")
	var st unix.Statfs_t
	if unix.Statfs("/", &st) == nil {
		m.DiskTotal = st.Blocks * uint64(st.Bsize)
		m.DiskUsed = m.DiskTotal - st.Bfree*uint64(st.Bsize) // what Linux reserves for root is not in use
		// Nor is a swap file: it stands for memory, and the memory figure has it.
		m.DiskUsed -= min(swapFiles(text("/proc/swaps")), m.DiskUsed)
	}
	// The hottest of the sensors the kernel knows.
	for i := range 16 {
		if t := float64(readInt("/sys/class/thermal/thermal_zone"+strconv.Itoa(i)+"/temp")) / 1000; t > m.Temp && t < 150 {
			m.Temp = t
		}
	}
	for i := range 16 {
		dir := "/sys/class/hwmon/hwmon" + strconv.Itoa(i)
		switch text(dir + "/name") {
		case "coretemp", "k10temp", "cpu_thermal":
			if t := float64(readInt(dir+"/temp1_input")) / 1000; t > m.Temp && t < 150 {
				m.Temp = t
			}
		}
	}
	return m
}

// CPUShares returns a function that tells which percentage of the time the
// processors spent in programs, in the kernel and on interrupts since it was
// last called.
func CPUShares() func() (user, system, irq float64) {
	read := func() (t [4]uint64) { // user, system, interrupts, everything
		line, _, _ := strings.Cut(text("/proc/stat"), "\n")
		for i, f := range strings.Fields(line) {
			if i == 0 || i > 8 {
				continue
			}
			n, _ := strconv.ParseUint(f, 10, 64)
			switch i {
			case 1, 2:
				t[0] += n
			case 3:
				t[1] += n
			case 6, 7:
				t[2] += n
			}
			t[3] += n
		}
		return t
	}
	last := read()
	return func() (float64, float64, float64) {
		now := read()
		total := float64(now[3] - last[3])
		share := func(i int) float64 {
			if total <= 0 || now[i] < last[i] {
				return 0
			}
			return 100 * float64(now[i]-last[i]) / total
		}
		u, s, q := share(0), share(1), share(2)
		last = now
		return u, s, q
	}
}
