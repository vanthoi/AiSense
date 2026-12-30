package web

import (
	"bufio"
	"os"
	"strings"
	"sync"
)

// Who made a device, told by the start of its hardware address. The table comes
// with every Ubuntu (udev), so nothing is added to the program or installed.
var vendorFile = "/usr/lib/udev/hwdb.d/20-OUI.hwdb"

var vendorCache struct {
	sync.Mutex
	known map[string]string // by the hex digits of the address
}

// vendors gives the maker of each address that has one. A made-up address, as
// phones use, has none.
func vendors(macs []string) map[string]string {
	digits := func(mac string) string {
		d := strings.ToUpper(strings.ReplaceAll(mac, ":", ""))
		if len(d) != 12 || strings.ContainsRune("26AE", rune(d[1])) {
			return ""
		}
		return d
	}
	vendorCache.Lock()
	defer vendorCache.Unlock()
	if vendorCache.known == nil {
		vendorCache.known = map[string]string{}
	}
	wanted := map[string]bool{}
	for _, m := range macs {
		if d := digits(m); d != "" {
			if _, ok := vendorCache.known[d]; !ok {
				wanted[d] = true
			}
		}
	}
	if len(wanted) > 0 {
		lookVendors(wanted)
	}
	out := map[string]string{}
	for _, m := range macs {
		if v := vendorCache.known[digits(m)]; v != "" {
			out[m] = v
		}
	}
	return out
}

// lookVendors reads the table once for all of them. The longest prefix wins:
// some blocks are shared out in small parts.
func lookVendors(wanted map[string]bool) {
	f, err := os.Open(vendorFile)
	if err != nil {
		return // asked again next time
	}
	defer f.Close()
	longest := map[string]int{}
	var prefix string
	for lines := bufio.NewScanner(f); lines.Scan(); {
		line := lines.Text()
		if p, ok := strings.CutPrefix(line, "OUI:"); ok {
			prefix = strings.TrimSuffix(p, "*")
			continue
		}
		name, ok := strings.CutPrefix(line, " ID_OUI_FROM_DATABASE=")
		if !ok || prefix == "" {
			continue
		}
		for d := range wanted {
			if len(prefix) > longest[d] && strings.HasPrefix(d, prefix) {
				longest[d], vendorCache.known[d] = len(prefix), name
			}
		}
	}
	for d := range wanted {
		if _, ok := vendorCache.known[d]; !ok {
			vendorCache.known[d] = ""
		}
	}
}
