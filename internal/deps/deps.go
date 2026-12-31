// Package deps lists everything AiSense needs from the system, in one place,
// so that the installer and the dashboard agree on what is missing.
package deps

import (
	"maps"
	"os"
	"os/exec"
	"slices"
	"strings"
)

type need struct {
	pkg, what string // Ubuntu package; a command, or a path when it starts with "/"
}

// Every external program run anywhere in AiSense must be here.
var needs = []need{
	{"nftables", "nft"},
	{"dnsmasq", "dnsmasq"},
	{"dnsmasq", "/usr/lib/systemd/system/dnsmasq.service"}, // dnsmasq-base has only the program
	{"chrony", "chronyc"},
	{"iproute2", "ip"},
	{"iproute2", "ss"},
	{"iproute2", "tc"},
	{"netplan.io", "netplan"},
	{"systemd", "systemctl"},
	{"systemd", "timedatectl"},
	{"systemd", "systemd-run"},
	{"systemd", "journalctl"},
	{"systemd", "networkctl"},
	{"udev", "udevadm"},
	{"systemd", "systemd-creds"},
	{"systemd-resolved", "resolvectl"},
	{"kmod", "modprobe"},
	{"apt", "apt-cache"},
	{"apt", "apt-config"},
	{"apt", "apt-get"},
	{"apt", "apt-mark"},
	{"dpkg", "dpkg"},
	{"dpkg", "dpkg-query"},
	{"openssh-client", "sftp"},
	{"openssh-client", "ssh-keygen"},
}

// minimum is the oldest version of a package this version of AiSense is tested
// with: what Ubuntu 26.04 came with. Raise it here when new code needs more;
// the installer then brings older ones up to date.
var minimum = map[string]string{
	"nftables":   "1.1.6",
	"dnsmasq":    "2.92",
	"iproute2":   "6.19.0",
	"netplan.io": "1.2",
	"systemd":    "259.5",
}

type Missing struct{ Package, What string }

// older compares versions the way Ubuntu does. An unknown version is not older.
func older(version, than string) bool {
	return version != "" && version != "(none)" && exec.Command("dpkg", "--compare-versions", version, "lt", than).Run() == nil
}

// installed is the version of a package, or "".
func installed(pkg string) string {
	b, err := exec.Command("dpkg-query", "-W", "-f", "${db:Status-Abbrev}${Version}", pkg).Output()
	return present(string(b), err)
}

// present reads "ii 1.0": wanted and installed. The first letter is another
// one, such as "h", while updates of the package are held.
func present(s string, err error) string {
	if err != nil || len(s) < 4 || s[1] != 'i' {
		return ""
	}
	return s[3:]
}

// outdated lists packages that are too old. version tells which one to look
// at: the one installed, or the one an update would bring.
func outdated(version func(string) string) (out []Missing) {
	for _, p := range slices.Sorted(maps.Keys(minimum)) {
		if v := version(p); older(v, minimum[p]) {
			out = append(out, Missing{p, "version " + minimum[p] + " or newer, not " + v})
		}
	}
	return out
}

// Unavailable lists packages for which the archive of this Ubuntu has nothing new enough.
func Unavailable() []Missing {
	return outdated(func(p string) string {
		b, _ := exec.Command("apt-cache", "policy", p).Output()
		_, s, _ := strings.Cut(string(b), "Candidate: ")
		s, _, _ = strings.Cut(s, "\n")
		return s
	})
}

func Check() []Missing {
	var out []Missing
	for _, n := range needs {
		var err error
		if strings.HasPrefix(n.what, "/") {
			_, err = os.Stat(n.what)
		} else {
			_, err = exec.LookPath(n.what)
		}
		if err != nil {
			out = append(out, Missing{n.pkg, n.what})
		}
	}
	return append(out, outdated(installed)...)
}

// Packages returns every required package, once each.
func Packages() []string {
	var out []string
	for _, n := range needs {
		if !slices.Contains(out, n.pkg) {
			out = append(out, n.pkg)
		}
	}
	return out
}

// PPPoE reports whether the kernel has the driver a PPPoE WAN needs. Some
// cloud kernels ship it separately, in linux-modules-extra.
func PPPoE() bool { return driver("pppoe") }

// WireGuard reports whether the kernel has the driver the VPN needs.
func WireGuard() bool { return driver("wireguard") }

var sysModules, libModules = "/sys/module/", "/usr/lib/modules/" // tests replace them

// driver is false only when the driver is known to be missing. The service is
// not allowed to look at the modules (ProtectKernelModules), where modprobe
// finds nothing and would report every driver as missing.
func driver(name string) bool {
	if _, err := os.Stat(sysModules + name); err == nil {
		return true
	}
	if _, err := os.ReadDir(libModules); err != nil {
		return true
	}
	return exec.Command("modprobe", "-n", "-q", name).Run() == nil
}

// Programs only some need; the web page offers to install them there.
var optional = []need{{"iw", "iw"}, {"strongswan-swanctl", "swanctl"}, {"ethtool", "ethtool"}, {"nut-client", "upsc"}, {"rclone", "rclone"}, {"ldap-utils", "ldapsearch"}, {"ldap-utils", "ldapwhoami"}, {"conntrackd", "conntrackd"}}

// WiFi reports whether what a Wi-Fi access point needs, besides hostapd, is there.
func WiFi() bool {
	_, err := exec.LookPath(optional[0].what)
	return err == nil
}
