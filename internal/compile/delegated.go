package compile

import (
	"encoding/hex"
	"net/netip"
	"os"
	"strconv"
	"strings"
)

// delegated lists the prefixes the provider has given this machine. networkd
// keeps a route that refuses each, so that what no LAN uses of it does not go
// back out: the only place their true length is told. Tests replace it.
var delegated = func() []netip.Prefix {
	b, _ := os.ReadFile("/proc/net/ipv6_route")
	return refused(string(b))
}

// refused picks those routes out of /proc/net/ipv6_route.
func refused(table string) (out []netip.Prefix) {
	const reject = 0x200
	for _, l := range strings.Split(table, "\n") {
		f := strings.Fields(l)
		if len(f) < 10 {
			continue
		}
		raw, e1 := hex.DecodeString(f[0])
		bits, e2 := strconv.ParseUint(f[1], 16, 8)
		flags, e3 := strconv.ParseUint(f[8], 16, 32)
		if a, ok := netip.AddrFromSlice(raw); ok && e1 == nil && e2 == nil && e3 == nil &&
			flags&reject != 0 && bits >= 32 && bits < 64 && a.IsGlobalUnicast() && !a.IsPrivate() {
			out = append(out, netip.PrefixFrom(a, int(bits)))
		}
	}
	return out
}
