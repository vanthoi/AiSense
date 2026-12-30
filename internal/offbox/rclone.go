package offbox

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	"aisense/internal/config"
	"aisense/internal/secret"
)

const tokenPurpose = "offbox-token"

// rclone reaches what the system itself cannot: FTP, Windows shares and the
// cloud services. Its settings file holds passwords, so it exists only while a
// command runs.
type rclone struct {
	o   config.Offbox
	dir string
}

// Rclone is the program; tests replace it.
var Rclone = "rclone"

func (r *rclone) section(ctx context.Context) ([][2]string, error) {
	if r.o.Kind == "cloud" {
		kv, err := config.ParseRclone(r.o.Cloud)
		if err != nil {
			return nil, err
		}
		// A service that hands out a new token each time: go on with the last one.
		if b, err := os.ReadFile(r.tokenFile()); err == nil {
			if t, err := secret.Open(tokenPurpose, string(b)); err == nil {
				for i := range kv {
					if kv[i][0] == "token" {
						kv[i][1] = t
					}
				}
			}
		}
		return kv, nil
	}
	host, port := r.o.Address, ""
	if h, p, err := net.SplitHostPort(r.o.Address); err == nil {
		host, port = h, p
	}
	kv := [][2]string{{"type", r.o.Kind}, {"host", strings.Trim(host, "[]")}, {"user", r.o.User}}
	if port != "" {
		kv = append(kv, [2]string{"port", port})
	}
	if r.o.Passwd != "" {
		// rclone wants it scrambled; given on standard input, not as an argument.
		c := exec.CommandContext(ctx, Rclone, "obscure", "-")
		c.Stdin = strings.NewReader(r.o.Passwd)
		out, err := c.Output()
		if err != nil {
			return nil, errors.New("rclone is not installed")
		}
		kv = append(kv, [2]string{"pass", strings.TrimSpace(string(out))})
	}
	if r.o.Kind == "ftp" && !r.o.Plain {
		kv = append(kv, [2]string{"explicit_tls", "true"})
		if r.o.OwnCert {
			kv = append(kv, [2]string{"no_check_certificate", "true"})
		}
	}
	return kv, nil
}

// The token kept belongs to the settings it came from.
func (r *rclone) tokenFile() string {
	h := sha256.Sum256([]byte(r.o.Cloud))
	return filepath.Join(r.dir, "token-"+hex.EncodeToString(h[:8]))
}

func (r *rclone) folder() string {
	if r.o.Path == "" && r.o.Kind == "cloud" {
		return "aisense-backup"
	}
	return r.o.Path
}

func (r *rclone) run(ctx context.Context, command string, args ...string) (string, error) {
	kv, err := r.section(ctx)
	if err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp("", "aisense-rclone-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	file := "[dest]\n"
	for _, x := range kv {
		file += x[0] + " = " + x[1] + "\n"
	}
	conf := filepath.Join(tmp, "rclone.conf")
	if err := os.WriteFile(conf, []byte(file), 0o600); err != nil {
		return "", err
	}
	c := exec.CommandContext(ctx, Rclone, append([]string{command, "--config", conf, "--cache-dir", tmp,
		"--retries", "1", "--low-level-retries", "2", "--contimeout", "15s", "--timeout", "60s"}, args...)...)
	var out, errs bytes.Buffer
	c.Stdout, c.Stderr = &out, &errs
	err = c.Run()
	if r.o.Kind == "cloud" {
		r.keepToken(conf, kv)
	}
	if err != nil {
		why := strings.TrimSpace(errs.String())
		if errors.Is(err, exec.ErrNotFound) {
			why = "rclone is not installed"
		} else if why == "" {
			why = err.Error()
		}
		return "", errors.New(why[max(0, len(why)-300):])
	}
	return out.String(), nil
}

func (r *rclone) keepToken(conf string, before [][2]string) {
	b, err := os.ReadFile(conf)
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(b), "\n") {
		if k, v, ok := strings.Cut(line, " = "); ok && k == "token" {
			for _, x := range before {
				if x[0] == "token" && x[1] != v && secret.Ready() {
					os.WriteFile(r.tokenFile(), []byte(secret.Seal(tokenPurpose, v)), 0o600)
				}
			}
		}
	}
}

func (r *rclone) remote(name string) string { return "dest:" + path.Join(r.folder(), name) }

func (r *rclone) List(ctx context.Context) ([]string, error) {
	out, err := r.run(ctx, "lsf", "--files-only", "--", r.remote(""))
	if err != nil {
		return nil, err
	}
	return strings.Fields(out), nil
}

func (r *rclone) Put(ctx context.Context, name string, data []byte) error {
	tmp := filepath.Join(r.dir, "sending")
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	defer os.Remove(tmp)
	_, err := r.run(ctx, "copyto", "--", tmp, r.remote(name))
	return err
}

func (r *rclone) Get(ctx context.Context, name string) ([]byte, error) {
	tmp := filepath.Join(r.dir, "fetched")
	os.Remove(tmp)
	defer os.Remove(tmp)
	if _, err := r.run(ctx, "copyto", "--", r.remote(name), tmp); err != nil {
		return nil, err
	}
	return readLimited(tmp)
}

func (r *rclone) Delete(ctx context.Context, name string) error {
	_, err := r.run(ctx, "deletefile", "--", r.remote(name))
	return err
}
