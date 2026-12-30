package engine

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"time"

	"aisense/internal/compile"
	"aisense/internal/config"
	"aisense/internal/trace"
)

func (p Paths) sshConf() string { return filepath.Join(p.SSH, "sshd_config.d", "00-aisense.conf") }
func (p Paths) sshKeys() string { return filepath.Join(p.SSH, compile.SSHKeys) }

// sshBefore remembers that SSH was off before AiSense took over.
func (p Paths) sshBefore() string { return filepath.Join(p.State, "ssh-was-off") }

// Tries the settings before they are used, and that they really hold.
const sshTest = `mkdir -p /run/sshd && /usr/sbin/sshd -t && /usr/sbin/sshd -T | grep -qx "passwordauthentication $1"`

// The port of a socket unit is made from sshd_config when systemd reloads.
// People who are connected stay connected. The two units pull each other along,
// so they are stopped and started in order instead of restarted; the counters
// are cleared because systemd gives up on a unit that starts often. The service
// is started too, not left to the first visitor, so that a fault shows here.
const sshOn = `systemctl daemon-reload; u=ssh.service
systemctl cat ssh.socket >/dev/null 2>&1 && u="ssh.socket ssh.service"
systemctl enable -q ${u%% *} || exit 1
for try in 1 2 3; do
systemctl stop $u; systemctl reset-failed $u 2>/dev/null
systemctl start ${u%% *} && systemctl start ssh.service && sleep 0.3 && systemctl is-active -q ssh.service && systemctl reset-failed $u 2>/dev/null; systemctl is-active -q ssh.service && exit 0
sleep 1; done; exit 1`
const sshOff = `systemctl disable -q --now ssh.socket ssh.service 2>/dev/null; ! systemctl is-active -q ssh.socket && ! systemctl is-active -q ssh.service`

// sh runs a script outside the sandbox. systemd would fill in $names itself,
// before the shell sees them.
func (e *Engine) sh(script string, args ...string) error {
	return e.run("", "systemd-run", append([]string{"--quiet", "--wait", "--collect", "--pipe", "--expand-environment=no", "/bin/sh", "-c", script, "sh"}, args...)...)
}

// sshAnswers connects and waits for the greeting: a server that hangs still
// counts as active for systemd, and may even hold the port.
func sshAnswers(port int) bool {
	for _, host := range []string{"127.0.0.1", "::1"} {
		c, err := net.DialTimeout("tcp", net.JoinHostPort(host, strconv.Itoa(port)), 3*time.Second)
		if err != nil {
			continue
		}
		c.SetDeadline(time.Now().Add(5 * time.Second))
		b := make([]byte, 4)
		_, err = io.ReadFull(c, b)
		greeted := err == nil && string(b) == "SSH-"
		if greeted {
			// Said hello and left in order, the server notes it in passing;
			// a connection just cut off it reports as an error, every time.
			if _, err := c.Write([]byte("SSH-2.0-AiSense_check\r\n")); err == nil {
				if t, ok := c.(*net.TCPConn); ok && t.CloseWrite() == nil {
					io.Copy(io.Discard, io.LimitReader(c, 64<<10))
				}
			}
		}
		c.Close()
		if greeted {
			return true
		}
	}
	return false
}

func (e *Engine) sshActive() bool {
	return e.run("", "systemctl", "is-active", "--quiet", "ssh.socket") == nil || e.run("", "systemctl", "is-active", "--quiet", "ssh.service") == nil
}

// SSHStatus is what the services page shows: whether SSH is meant to run
// (managed is false while AiSense leaves it alone) and what it does.
func (e *Engine) SSHStatus() (managed, wanted bool, state string) {
	c, _ := e.Live()
	port := c.SSHPort()
	if c.SSH == nil {
		port = e.SSHD().Port
	}
	switch {
	case port != 0 && e.Answers(port):
		state = "running"
	case c.SSH != nil && c.SSH.Enabled:
		state = "failed"
	case c.SSH != nil && e.sshActive():
		state = "running" // although it is off
	case c.SSH == nil && e.sshActive():
		state = "failed"
	default:
		state = "stopped"
	}
	return c.SSH != nil, c.SSH != nil && c.SSH.Enabled, state
}

// Each greeting leaves a line in the journal of the SSH server, written to disk:
// every few seconds that is most of what a quiet firewall writes. So while the
// server is up, one that answered is believed for a while.
const greetEvery = 10 * time.Minute

type greeting struct {
	port int
	at   time.Time
}

func (e *Engine) answeredLately(port int) bool {
	if g := e.greeted.Load(); g != nil && g.port == port && time.Since(g.at) < greetEvery && e.sshActive() {
		return true
	}
	if !e.Answers(port) {
		e.greeted.Store(nil)
		return false
	}
	e.greeted.Store(&greeting{port, time.Now()})
	return true
}

// SSHWrong says what differs from the SSH page: "running" although turned off,
// or "silent" although on. It is "" when all is well, or SSH is left to Ubuntu.
func (e *Engine) SSHWrong() string {
	c, _ := e.Live()
	switch {
	case c.SSH == nil || e.paths.SSH == "":
	case !c.SSH.Enabled:
		if e.sshActive() {
			return "running"
		}
	case !e.answeredLately(c.SSHPort()):
		return "silent"
	}
	return ""
}

// FixSSH brings SSH to what the SSH page says, if what was found still holds.
// Sessions that are open stay open.
func (e *Engine) FixSSH(wrong string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	c := e.running
	if e.trial != nil {
		c = e.trial
	}
	switch {
	case c.SSH == nil:
	case wrong == "running" && !c.SSH.Enabled:
		return e.sh(sshOff)
	case wrong == "silent" && c.SSH.Enabled:
		if err := e.sh(sshOn); err != nil {
			return err
		}
		if !e.Answers(c.SSHPort()) {
			return fmt.Errorf("the SSH server still does not answer on port %d", c.SSHPort())
		}
	}
	return nil
}

// RestartSSH is the button on the services page.
func (e *Engine) RestartSSH() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.sh(sshOn)
}

// ssh sets up the SSH server. Without settings it stays as Ubuntu has it.
func (e *Engine) ssh(c, prev *config.Config) error {
	if e.paths.SSH == "" || prev != nil && reflect.DeepEqual(c.SSH, prev.SSH) {
		return nil
	}
	_, err := os.Stat(e.paths.sshConf())
	ours := err == nil
	if c.SSH == nil {
		if !ours {
			return nil
		}
		e.step("SSH, back to the settings of Ubuntu")
		if err := errors.Join(os.Remove(e.paths.sshConf()), os.RemoveAll(e.paths.sshKeys())); err != nil {
			return err
		}
		if _, err := os.Stat(e.paths.sshBefore()); err == nil {
			return errors.Join(e.sh(sshOff), os.Remove(e.paths.sshBefore()))
		}
		return e.sh(sshOn)
	}
	changed := e.sshChanged(c)
	if !changed && prev == nil { // at start everything is as it was left
		return nil
	}
	e.step("SSH")
	if c.SSH.Enabled && !c.SSH.Password && !e.restoring {
		own := []string{}
		for _, k := range c.SSH.Keys {
			own = append(own, k.Account)
		}
		if e.SSHD().Usable(own, c.SSH.Only) == 0 {
			return errors.New("nobody could sign in by SSH: add a key for an account of this machine first, or allow passwords")
		}
	}
	if !ours && e.run("", "systemctl", "is-active", "--quiet", "ssh.socket") != nil && e.run("", "systemctl", "is-active", "--quiet", "ssh.service") != nil {
		e.logIf(writeFile(e.paths.sshBefore(), nil))
	}
	old, _ := os.ReadFile(e.paths.sshConf())
	if err := e.writeSSH(c); err != nil {
		return err
	}
	if !c.SSH.Enabled {
		log.Print("SSH is turned off")
		return e.sh(sshOff)
	}
	want := "no"
	if c.SSH.Password {
		want = "yes"
	}
	if err := e.sh(sshTest, want); err != nil {
		trace.Errorf("the SSH server does not accept its settings: %v", err)
		// Never leave a file behind that keeps SSH from starting.
		if old == nil {
			e.logIf(os.Remove(e.paths.sshConf()))
		} else {
			e.logIf(WriteFile(e.paths.sshConf(), old, 0o644))
		}
		return errors.New("the SSH server does not accept these settings. Another file in /etc/ssh may be in the way; the log says more")
	}
	log.Printf("SSH is on: port %d, passwords %s, %d keys", c.SSHPort(), want, len(c.SSH.Keys))
	return e.sh(sshOn)
}

func (e *Engine) sshChanged(c *config.Config) bool {
	if b, err := os.ReadFile(e.paths.sshConf()); err != nil || string(b) != compile.SSHD(c) {
		return true
	}
	keys := compile.AuthorizedKeys(c)
	l, _ := os.ReadDir(e.paths.sshKeys())
	if len(l) != len(keys) {
		return true
	}
	for a, s := range keys {
		if b, _ := os.ReadFile(filepath.Join(e.paths.sshKeys(), a)); string(b) != s {
			return true
		}
	}
	return false
}

func (e *Engine) writeSSH(c *config.Config) error {
	keys := compile.AuthorizedKeys(c)
	for _, d := range []string{e.paths.sshKeys(), filepath.Dir(e.paths.sshConf())} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	l, _ := os.ReadDir(e.paths.sshKeys())
	for _, f := range l {
		if _, ok := keys[f.Name()]; !ok {
			if err := os.Remove(filepath.Join(e.paths.sshKeys(), f.Name())); err != nil {
				return err
			}
		}
	}
	for a, s := range keys { // sshd reads them as the user who signs in
		if err := WriteFile(filepath.Join(e.paths.sshKeys(), a), []byte(s), 0o644); err != nil {
			return err
		}
	}
	return WriteFile(e.paths.sshConf(), []byte(compile.SSHD(c)), 0o644)
}
