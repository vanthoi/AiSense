package plugin

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// The plugin standard, enforced in the same way for authors ("aisense plugin
// check") and at install time.

var (
	reSemver = regexp.MustCompile(`^(0|[1-9]\d{0,5})\.(0|[1-9]\d{0,5})\.(0|[1-9]\d{0,5})$`)
	reMax    = regexp.MustCompile(`^(0|[1-9]\d{0,5})(\.(0|[1-9]\d{0,5})){0,2}$`)
)

// compare orders dotted versions over the components both have, so that
// 0.2.7 counts as equal to the limit "0.2".
func compare(a, b string) int {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := range min(len(x), len(y)) {
		p, _ := strconv.Atoi(x[i])
		q, _ := strconv.Atoi(y[i])
		if p != q {
			return p - q
		}
	}
	return 0
}

// Compatible reports why m cannot run on this AiSense version, if so. It is
// asked again on every start, so updating AiSense blocks plugins that no
// longer fit, and updating the plugin releases it.
func (m *Manifest) Compatible(core string) error {
	if m.API != APIVersion {
		return fmt.Errorf("the plugin uses API %d, but AiSense %s uses API %d", m.API, core, APIVersion)
	}
	if !reSemver.MatchString(core) { // development build
		return nil
	}
	if compare(core, m.MinCore) < 0 {
		return fmt.Errorf("the plugin needs AiSense %s or newer, this machine runs %s", m.MinCore, core)
	}
	if m.MaxCore != "" && compare(core, m.MaxCore) > 0 {
		return fmt.Errorf("the plugin supports AiSense up to %s, this machine runs %s", m.MaxCore, core)
	}
	return nil
}

// Pack builds a standard package from a source directory. It refuses anything
// AiSense would refuse to install.
func Pack(dir, arch string) (name string, archive []byte, m *Manifest, err error) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		if rel == "." {
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") || d.Name() == "__pycache__" { // .git and editor files
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		i, err := d.Info()
		if err != nil {
			return err
		}
		if !i.Mode().IsRegular() {
			return fmt.Errorf("%s: a plugin package cannot contain links or special files", rel)
		}
		if strings.HasSuffix(rel, Extension) || strings.HasSuffix(rel, Extension+".sha256") { // earlier output
			return nil
		}
		mode := int64(0o644)
		if i.Mode()&0o100 != 0 {
			mode = 0o755
		}
		if err := tw.WriteHeader(&tar.Header{Name: filepath.ToSlash(rel), Mode: mode, Size: i.Size(), ModTime: i.ModTime()}); err != nil {
			return err
		}
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(tw, f)
		return err
	})
	if err = errors.Join(err, tw.Close(), gz.Close()); err != nil {
		return "", nil, nil, err
	}
	if m, err = Check(buf.Bytes()); err != nil {
		return "", nil, nil, err
	}
	name = m.ID + "-" + m.Version
	if arch != "" {
		name += "-linux-" + arch
	}
	return name + Extension, buf.Bytes(), m, nil
}

// Check validates a package against the standard.
func Check(archive []byte) (*Manifest, error) {
	if len(archive) > MaxArchive {
		return nil, fmt.Errorf("the plugin package is larger than %d MB", MaxArchive>>20)
	}
	return inspect(archive)
}

// Sum is the checksum published next to a package.
func Sum(b []byte) string { return sum(b) }
