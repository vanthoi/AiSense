package web

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Installing the updates of Ubuntu from the page: a firewall that nobody signs
// in to would never get them otherwise.

const (
	ubuntuUnit = "aisense-ubuntu-update"
	// The last line of the log says how it ended.
	ubuntuResult = "AISENSE-RESULT "
	// What apt upgrade does, asking nothing and keeping the settings that are
	// there. Packages held back by AiSense stay held.
	ubuntuScript = `export DEBIAN_FRONTEND=noninteractive
apt-get -q -o Acquire::Retries=1 update &&
apt-get -q -y --with-new-pkgs -o DPkg::Lock::Timeout=300 -o Dpkg::Options::=--force-confdef -o Dpkg::Options::=--force-confold upgrade
r=$?
# The packages that were fetched are of no use once installed: hundreds of MB.
[ $r = 0 ] && apt-get clean
echo "` + ubuntuResult + `$r"`
)

var (
	ubuntuLog      = "/var/lib/aisense/ubuntu-update.log"
	ubuntuCheckLog = "/var/lib/aisense/ubuntu-check.log"
	rebootRequired = "/run/reboot-required"
	ubuntuRunning  = func(ctx context.Context) bool {
		b, _ := exec.CommandContext(ctx, "systemctl", "is-active", ubuntuUnit).Output()
		s := strings.TrimSpace(string(b))
		return s == "active" || s == "activating"
	}
)

// securityAuto says whether Ubuntu installs its security fixes by itself.
var securityAuto = func(ctx context.Context) bool {
	b, _ := exec.CommandContext(ctx, "apt-config", "shell", "v", "APT::Periodic::Unattended-Upgrade").Output()
	s := strings.TrimSpace(string(b))
	_, err := os.Stat("/usr/bin/unattended-upgrade")
	return err == nil && s != "" && s != "v='0'"
}

type ubuntuState struct {
	Auto    bool      `json:"auto"`
	Running bool      `json:"running"`
	Ended   time.Time `json:"ended,omitzero"`
	OK      bool      `json:"ok"`
	Reboot  bool      `json:"reboot"` // Ubuntu asks for a restart
	// While it runs: what it does, how much of it is done, and of how many
	// packages.
	Phase    string `json:"phase,omitempty"` // checking, downloading, installing
	Percent  int    `json:"percent,omitempty"`
	Packages int    `json:"packages,omitempty"`
}

var reCounts = regexp.MustCompile(`(?m)^(\d+) upgraded, (\d+) newly installed`)

// progress reads how far apt is from what it has written. Every package is
// unpacked and then set up; downloading comes before and is the first tenth.
func (st *ubuntuState) progress(log string) {
	m := reCounts.FindStringSubmatch(log)
	if m == nil {
		st.Phase, st.Percent = "checking", 2
		return
	}
	a, _ := strconv.Atoi(m[1])
	b, _ := strconv.Atoi(m[2])
	st.Packages = a + b
	done := strings.Count(log, "\nUnpacking ") + strings.Count(log, "\nSetting up ")
	if done == 0 || st.Packages == 0 {
		st.Phase, st.Percent = "downloading", 5
		return
	}
	st.Phase, st.Percent = "installing", min(99, 10+90*done/(2*st.Packages))
}

func needsReboot() bool {
	_, err := os.Stat(rebootRequired)
	return err == nil
}

func (s *Server) ubuntuState(r *http.Request) (any, error) {
	st := ubuntuState{Running: ubuntuRunning(r.Context()), Reboot: needsReboot(), Auto: securityAuto(r.Context())}
	if st.Running {
		b, _ := os.ReadFile(ubuntuLog)
		st.progress(string(b))
	} else if b, err := os.ReadFile(ubuntuLog); err == nil {
		if i := strings.LastIndex(string(b), ubuntuResult); i >= 0 {
			line, _, _ := strings.Cut(string(b)[i+len(ubuntuResult):], "\n")
			code, err := strconv.Atoi(strings.TrimSpace(line))
			st.OK = err == nil && code == 0
		}
		if fi, err := os.Stat(ubuntuLog); err == nil {
			st.Ended = fi.ModTime()
		}
	}
	return st, nil
}

// updateUbuntu starts the update in a unit of its own, so that it goes on when
// the page is closed or AiSense itself is restarted by it.
func (s *Server) updateUbuntu(r *http.Request) (any, error) {
	if ubuntuRunning(r.Context()) {
		return nil, errors.New("Ubuntu is being updated already")
	}
	if !online(r.Context()) {
		return nil, errors.New("there is no Internet connection, so the packages cannot be downloaded. Nothing was changed. Check the WAN connection, then try again")
	}
	head := time.Now().Format("2006-01-02 15:04:05") + " apt update, apt upgrade\n"
	if err := os.WriteFile(ubuntuLog, []byte(head), 0o600); err != nil {
		return nil, err
	}
	log.Printf("updating Ubuntu (from %s)", from(r))
	return true, aptRun(20*time.Second, "", "systemd-run", "--quiet", "--collect", "--unit="+ubuntuUnit,
		"--property=StandardOutput=append:"+ubuntuLog, "--property=StandardError=append:"+ubuntuLog,
		"--setenv=LC_ALL=C.UTF-8", "/bin/sh", "-c", ubuntuScript)
}
