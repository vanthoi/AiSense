package config

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// The services a pasted rclone section may name: all of them only talk to a
// server. Others reach into this machine, such as "local", or can run a
// program, such as "sftp".
var cloudTypes = []string{"drive", "onedrive", "dropbox", "s3", "b2", "box", "pcloud", "mega", "google cloud storage", "azureblob"}

// ParseRclone reads one section of an rclone configuration into keys and
// values, and refuses whatever names a file or a command of this machine.
func ParseRclone(s string) ([][2]string, error) {
	var kv [][2]string
	sections := 0
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "---") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			if sections++; sections > 1 || len(kv) > 0 {
				return nil, errors.New("paste one section of the rclone configuration only")
			}
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if !ok || k == "" || strings.ContainsFunc(k, func(r rune) bool { return !(r == '_' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9') }) || strings.ContainsFunc(v, func(r rune) bool { return r < ' ' && r != '\t' }) {
			return nil, errors.New("this is not a section of an rclone configuration")
		}
		if strings.Contains(k, "command") || strings.Contains(k, "file") || k == "ssh" || k == "env_auth" && v != "false" {
			return nil, fmt.Errorf("the line %q reaches into this machine and is not accepted", k)
		}
		kv = append(kv, [2]string{k, v})
	}
	for _, x := range kv {
		if x[0] == "type" {
			if !slices.Contains(cloudTypes, x[1]) {
				return nil, fmt.Errorf("the service %q is not supported here", x[1])
			}
			return kv, nil
		}
	}
	return nil, errors.New("the section has no line that says type =")
}
