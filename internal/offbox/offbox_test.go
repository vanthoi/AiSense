package offbox

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"

	"aisense/internal/config"
)

// Each kind against a real server, which rclone plays. It runs when RCLONE names
// the program.
func TestDestinations(t *testing.T) {
	bin := os.Getenv("RCLONE")
	if bin == "" {
		t.Skip("set RCLONE to the program to run this")
	}
	Rclone = bin
	ctx, end := context.WithTimeout(context.Background(), 2*time.Minute)
	defer end()
	dir, served := t.TempDir(), t.TempDir()
	os.Mkdir(filepath.Join(served, "backup"), 0o700)
	certFile, keyFile := selfSigned(t, dir)
	free := func() string {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer l.Close()
		return strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
	}
	serve := func(port string, args ...string) {
		c := exec.Command(bin, append([]string{"serve"}, append(args, "--addr", "127.0.0.1:"+port, served)...)...)
		c.Stderr = os.Stderr
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Process.Kill(); c.Wait() })
		for range 100 {
			if x, err := net.Dial("tcp", "127.0.0.1:"+port); err == nil {
				x.Close()
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
		t.Fatal("the server did not start")
	}
	sshState := filepath.Join(dir, "sftp")
	key, err := PublicKey(sshState)
	if err != nil {
		t.Fatal(err)
	}
	keys := filepath.Join(dir, "authorized")
	os.WriteFile(keys, []byte(key+"\n"), 0o600)
	sshPort, ftpPort, davPort := free(), free(), free()
	serve(sshPort, "sftp", "--authorized-keys", keys)
	// rclone 1.60 serves no FTP: pyftpdlib does, when it is there.
	ftpd := exec.Command("python3", "-c", `import sys
from pyftpdlib.authorizers import DummyAuthorizer
from pyftpdlib.handlers import TLS_FTPHandler
from pyftpdlib.servers import FTPServer
a = DummyAuthorizer(); a.add_user("nas", "s3cret pass", sys.argv[1], perm="elradfmwMT")
h = TLS_FTPHandler; h.authorizer = a; h.certfile = sys.argv[3]; h.keyfile = sys.argv[4]
h.tls_control_required = True; h.tls_data_required = True
FTPServer(("127.0.0.1", int(sys.argv[2])), h).serve_forever()`, served, ftpPort, certFile, keyFile)
	ftp := exec.Command("python3", "-c", "import pyftpdlib").Run() == nil
	if ftp {
		if err := ftpd.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { ftpd.Process.Kill(); ftpd.Wait() })
		for range 100 {
			if x, err := net.Dial("tcp", "127.0.0.1:"+ftpPort); err == nil {
				x.Close()
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	serve(davPort, "webdav", "--user", "nas", "--pass", "s3cret pass", "--cert", certFile, "--key", keyFile)

	for name, c := range map[string]struct {
		o     config.Offbox
		state string
	}{
		"sftp":   {config.Offbox{Kind: "sftp", Address: "127.0.0.1:" + sshPort, User: "nas", Path: "backup"}, sshState},
		"ftps":   {config.Offbox{Kind: "ftp", Address: "127.0.0.1:" + ftpPort, User: "nas", Passwd: "s3cret pass", Path: "backup", OwnCert: true}, filepath.Join(dir, "ftp")},
		"webdav": {config.Offbox{Kind: "webdav", Address: "https://127.0.0.1:" + davPort + "/backup/", User: "nas", Passwd: "s3cret pass", OwnCert: true}, filepath.Join(dir, "dav")},
	} {
		t.Run(name, func(t *testing.T) {
			if name == "ftps" && !ftp {
				t.Skip("pyftpdlib is not there")
			}
			s, err := Open(c.o, c.state)
			if err != nil {
				t.Fatal(err)
			}
			data := []byte("sealed backup " + name)
			file := "aisense-test-20261227-1200" + name + ".aisense-backup"
			if err := s.Put(ctx, file, data); err != nil {
				t.Fatal("put:", err)
			}
			l, err := s.List(ctx)
			if err != nil || !slices.Contains(l, file) {
				t.Fatal("list:", l, err)
			}
			b, err := s.Get(ctx, file)
			if err != nil || !bytes.Equal(b, data) {
				t.Fatalf("get: %q %v", b, err)
			}
			if err := s.Delete(ctx, file); err != nil {
				t.Fatal("delete:", err)
			}
			if l, _ := s.List(ctx); slices.Contains(l, file) {
				t.Fatal("still there")
			}
			if c.o.Passwd != "" {
				bad := c.o
				bad.Passwd = "wrong"
				w, _ := Open(bad, c.state)
				if _, err := w.List(ctx); err == nil {
					t.Error("a wrong password got in")
				} else {
					t.Log("wrong password:", err)
				}
			}
		})
	}
	// Without the option, a certificate of its own is refused.
	s, _ := Open(config.Offbox{Kind: "webdav", Address: "https://127.0.0.1:" + davPort + "/backup/", User: "nas", Passwd: "s3cret pass"}, filepath.Join(dir, "strict"))
	if _, err := s.List(ctx); err == nil {
		t.Error("an unknown certificate was accepted")
	}
}

func selfSigned(t *testing.T, dir string) (string, string) {
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	c := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "nas"}, IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, c, c, &k.PublicKey, k)
	if err != nil {
		t.Fatal(err)
	}
	kb, _ := x509.MarshalECPrivateKey(k)
	cf, kf := filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	os.WriteFile(cf, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600)
	os.WriteFile(kf, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: kb}), 0o600)
	return cf, kf
}
