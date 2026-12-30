package guard

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"time"

	"aisense/internal/trace"
)

// Who signed in and what was run as root, in a file of its own that is forced
// to disk line by line: the journal writes when it suits it, and a machine that
// is brought down takes its last lines with it.
const recordMost = 4 << 20 // then the file is kept as .1 and a new one begun

// What of the journal is recorded.
var recordMatches = []string{"_SYSTEMD_UNIT=ssh.service", "+", "SYSLOG_IDENTIFIER=sshd", "+", "SYSLOG_IDENTIFIER=sshd-session", "+",
	"SYSLOG_IDENTIFIER=sudo", "+", "SYSLOG_IDENTIFIER=su", "+", "SYSLOG_IDENTIFIER=login", "+", "SYSLOG_IDENTIFIER=systemd-logind"}

// The greeting by which AiSense sees that SSH still answers is no sign-in.
var ownCheck = regexp.MustCompile(`: Connection closed by (127\.0\.0\.1|::1) port \d+ \[preauth\]$`)

// Record copies those lines to path until ctx ends.
func Record(ctx context.Context, path string) {
	for ctx.Err() == nil {
		// From where the file ends, so that nothing is lost while AiSense was away.
		from := []string{"-n", "1000"}
		if st, err := os.Stat(path); err == nil {
			from = []string{"--since=@" + strconv.FormatInt(st.ModTime().Unix()+1, 10)}
		}
		args := append(append([]string{"-f", "-o", "short-iso"}, from...), recordMatches...)
		cmd := exec.CommandContext(ctx, "journalctl", args...)
		out, err := cmd.StdoutPipe()
		if err == nil {
			err = cmd.Start()
		}
		if err == nil {
			for sc := bufio.NewScanner(out); sc.Scan(); {
				if ownCheck.MatchString(sc.Text()) {
					continue
				}
				if err := appendSynced(path, sc.Text()); err != nil {
					trace.Warnf("the record of sign-ins cannot be written: %v", err)
				}
			}
			cmd.Wait()
		}
		select {
		case <-ctx.Done():
		case <-time.After(3 * time.Second):
		}
	}
}

func appendSynced(path, line string) error {
	if st, err := os.Stat(path); err == nil && st.Size() >= recordMost {
		if err := os.Rename(path, path+".1"); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.WriteString(line + "\n"); err != nil {
		return err
	}
	return f.Sync()
}
