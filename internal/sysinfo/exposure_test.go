package sysinfo

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExposure(t *testing.T) {
	d := t.TempDir()
	put := func(p, s string) {
		os.MkdirAll(filepath.Dir(filepath.Join(d, p)), 0o755)
		os.WriteFile(filepath.Join(d, p), []byte(s), 0o600)
	}
	put("usr/sbin/sshd", "")
	put("etc/systemd/system/sockets.target.wants/ssh.socket", "")
	put("etc/ssh/sshd_config", "Include /etc/ssh/sshd_config.d/*.conf\n#PasswordAuthentication yes\nPasswordAuthentication yes\n")
	put("etc/ssh/sshd_config.d/10-x.conf", "PasswordAuthentication no\n")
	put("etc/sudoers", "root ALL=(ALL) ALL\n# x NOPASSWD: ALL\n")
	put("etc/sudoers.d/old.bak", "x ALL=(ALL) NOPASSWD:ALL\n")
	if l := checkExposure(d); len(l) != 0 {
		t.Errorf("safe machine: %q", l)
	}
	put("etc/ssh/sshd_config.d/10-x.conf", "Match User bob\nPasswordAuthentication no\n")
	put("etc/sudoers.d/90-dev", "ubuntu ALL=(ALL) NOPASSWD:ALL\n")
	if l := checkExposure(d); len(l) != 2 {
		t.Errorf("open machine: %q", l)
	}
	os.Remove(filepath.Join(d, "etc/systemd/system/sockets.target.wants/ssh.socket"))
	if l := checkExposure(d); len(l) != 1 {
		t.Errorf("SSH is off: %q", l)
	}
}
