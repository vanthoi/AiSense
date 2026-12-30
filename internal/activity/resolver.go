package activity

import (
	"net/netip"
	"slices"
)

// Talking to a name server is asking where to go, not going there: it is
// neither counted nor kept. By port in the kernel (53 and 853), and by address
// for the public ones that are also asked over HTTPS.
var resolvers = []string{
	"1.1.1.1", "1.0.0.1", "2606:4700:4700::1111", "2606:4700:4700::1001",
	"8.8.8.8", "8.8.4.4", "2001:4860:4860::8888", "2001:4860:4860::8844",
	"9.9.9.9", "149.112.112.112", "2620:fe::fe", "2620:fe::9",
	"208.67.222.222", "208.67.220.220",
	"94.140.14.14", "94.140.15.15",
}

func resolver(ip string) bool {
	a, err := netip.ParseAddr(ip)
	return err == nil && slices.Contains(resolvers, a.String())
}
