package selfupdate

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"aisense/internal/update"
)

func pack(t *testing.T, files ...tar.Header) []byte {
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	w := tar.NewWriter(z)
	for _, h := range files {
		body := ""
		if h.Typeflag == tar.TypeReg {
			body = "content"
			h.Size, h.Mode = int64(len(body)), 0o755
		}
		if err := w.WriteHeader(&h); err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(body))
	}
	w.Close()
	z.Close()
	return b.Bytes()
}

func file(name string) tar.Header { return tar.Header{Name: name, Typeflag: tar.TypeReg} }

func TestUnpackRefuses(t *testing.T) {
	for why, p := range map[string][]byte{
		"leaving the folder": pack(t, file("a/../../x")),
		"a full path":        pack(t, file("/etc/x")),
		"a link":             pack(t, tar.Header{Name: "a/l", Typeflag: tar.TypeSymlink, Linkname: "/etc"}),
		"two folders":        pack(t, file("a/x"), file("b/x")),
		"a file twice":       pack(t, file("a/x"), file("a/x")),
		"nothing":            pack(t),
		"not a package":      []byte("hello"),
	} {
		if _, err := unpack(p, t.TempDir()); err == nil {
			t.Error(why, "accepted")
		}
	}
}

func TestInstall(t *testing.T) {
	pub, key, _ := ed25519.GenerateKey(nil)
	old := PublicKey
	PublicKey = base64.StdEncoding.EncodeToString(pub)
	defer func() { PublicKey = old }()

	pkg := pack(t, file("aisense-2.0.0-linux-amd64/aisense"), file("aisense-2.0.0-linux-amd64/install.sh"))
	sig := base64.StdEncoding.EncodeToString(ed25519.Sign(key, pkg))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/pkg":
			w.Write(pkg)
		case "/sig":
			w.Write([]byte(sig + "\n"))
		case "/bad":
			w.Write([]byte(base64.StdEncoding.EncodeToString(make([]byte, ed25519.SignatureSize))))
		}
	}))
	defer srv.Close()

	d := t.TempDir()
	var ran []string
	u := New("1.0.0", d, nil)
	u.Running, u.Script = filepath.Join(d, "running"), filepath.Join(d, "update.sh")
	u.Start = func(name string, args ...string) error {
		ran = append(ran, name+" "+strings.Join(args, " "))
		return os.WriteFile(u.Running, nil, 0o600)
	}
	held := "2.0.0"
	u.Version = func(string) (string, error) { return held, nil }
	r := update.Release{Version: "2.0.0", Package: srv.URL + "/pkg", Signature: srv.URL + "/sig"}
	if u.Install(r) == nil {
		t.Error("installed without update.sh")
	}
	os.WriteFile(u.Script, nil, 0o700)
	wait := func() State {
		for range 500 {
			if s := u.State(); s.Stage != "downloading" {
				return s
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("still downloading")
		return State{}
	}
	refused := func(why string, r update.Release) {
		t.Helper()
		if err := u.Install(r); err != nil {
			return
		}
		if s := wait(); s.Error == "" || ran != nil {
			t.Error(why, s, ran)
		}
	}
	for _, v := range []string{"1.0.0", "0.9.0"} {
		x := r
		x.Version = v
		refused("not newer: "+v, x)
	}
	x := r
	x.Signature = srv.URL + "/bad"
	refused("a wrong signature", x)
	x = r
	x.Package = ""
	refused("no package", x)
	held = "0.9.0"
	refused("an old program under a new number", r)

	held = "2.0.0"
	if err := u.Install(r); err != nil {
		t.Fatal(err)
	}
	if s := wait(); s.Stage != "installing" || s.Error != "" || len(ran) != 1 || !strings.Contains(ran[0], "--unit=aisense-update") || !strings.HasSuffix(ran[0], "aisense-2.0.0-linux-amd64 --yes") {
		t.Fatal(s, ran)
	}
	if u.Install(r) == nil {
		t.Error("two updates at once")
	}
	os.Remove(u.Running)
	os.WriteFile(u.Result, []byte(`{"ok":false,"from":"1.0.0","to":"2.0.0","why":"x","time":1}`), 0o600)
	if s := u.State(); s.Stage != "" || s.Last == nil || s.Last.OK || s.Last.From != "1.0.0" {
		t.Error(s)
	}
	if u.Failed() == nil || u.Failed() != nil {
		t.Error("a failure is told once")
	}
	os.WriteFile(u.LogFile, []byte("step 1\n"), 0o600)
	if u.Log() != "step 1\n" {
		t.Error(u.Log())
	}
}

func TestSign(t *testing.T) {
	d := t.TempDir()
	key, pkg := filepath.Join(d, "k", "key"), filepath.Join(d, "p")
	pub, err := Key(key)
	if err != nil {
		t.Fatal(err)
	}
	if again, _ := Key(key); again != pub {
		t.Error("another key the second time")
	}
	os.WriteFile(pkg, []byte("x"), 0o600)
	old := PublicKey
	defer func() { PublicKey = old }()
	if Sign(key, pkg) == nil {
		t.Error("signed with a key that machines do not know")
	}
	PublicKey = pub
	if err := Sign(key, pkg); err != nil {
		t.Fatal(err)
	}
	sig, _ := os.ReadFile(pkg + ".sig")
	if !verify([]byte("x"), sig) || verify([]byte("y"), sig) {
		t.Error("signature")
	}
}
