package sysinfo

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var exposure struct {
	sync.Mutex
	at   time.Time
	list []string
}

// Exposure lists settings of this machine that make it easy to take over.
// Encryption cannot protect secrets from someone who became root.
func Exposure() []string {
	exposure.Lock()
	defer exposure.Unlock()
	if time.Since(exposure.at) > time.Minute {
		exposure.at, exposure.list = time.Now(), checkExposure("/")
	}
	return exposure.list
}

func checkExposure(root string) []string {
	var out []string
	files, _ := filepath.Glob(filepath.Join(root, "etc/sudoers.d/*"))
	for _, f := range append([]string{filepath.Join(root, "etc/sudoers")}, files...) {
		// sudo ignores these names, for example backups.
		if n := filepath.Base(f); strings.Contains(n, ".") || strings.HasSuffix(n, "~") {
			continue
		}
		b, _ := os.ReadFile(f)
		for _, l := range strings.Split(string(b), "\n") {
			if l, _, _ = strings.Cut(l, "#"); strings.Contains(l, "NOPASSWD:") {
				out = append(out, fmt.Sprintf("sudo needs no password for %s (file %s). Whoever gets into that account controls this machine and can use every saved password.",
					strings.Fields(l)[0], strings.TrimPrefix(f, strings.TrimSuffix(root, "/"))))
				break
			}
		}
	}
	if _, err := os.Stat(filepath.Join(root, "usr/sbin/sshd")); err == nil && sshOn(root) && sshPasswords(root) {
		out = append(out, "SSH accepts passwords, which can be guessed. Add a key under System, General settings, SSH, then choose Key only.")
	}
	return out
}

// sshOn reports whether SSH starts with the machine.
func sshOn(root string) bool {
	for _, f := range []string{"sockets.target.wants/ssh.socket", "multi-user.target.wants/ssh.service"} {
		if _, err := os.Lstat(filepath.Join(root, "etc/systemd/system", f)); err == nil {
			return true
		}
	}
	return false
}

// sshPasswords follows sshd's rule that the first value found wins.
func sshPasswords(root string) bool {
	var read func(path string, depth int) string
	read = func(path string, depth int) string {
		b, _ := os.ReadFile(path)
		for _, l := range strings.Split(string(b), "\n") {
			f := strings.Fields(strings.Replace(l, "=", " ", 1))
			if len(f) < 2 {
				continue
			}
			switch strings.ToLower(f[0]) {
			case "match": // applies to some connections only
				return ""
			case "passwordauthentication":
				return strings.ToLower(strings.Trim(f[1], `"`))
			case "include":
				for _, g := range f[1:] {
					if !filepath.IsAbs(g) {
						g = "/etc/ssh/" + g
					}
					files, _ := filepath.Glob(filepath.Join(root, g))
					for _, p := range files {
						if depth < 4 {
							if v := read(p, depth+1); v != "" {
								return v
							}
						}
					}
				}
			}
		}
		return ""
	}
	return read(filepath.Join(root, "etc/ssh/sshd_config"), 0) != "no"
}
