package sysinfo

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"io"
	"net"
	"net/http/httptest"
	"testing"
	"time"
)

func TestEncryptedLookup(t *testing.T) {
	h := httptest.NewUnstartedServer(nil) // only for its certificate: example.com
	h.StartTLS()
	defer h.Close()
	l, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: h.TLS.Certificates})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				var n uint16
				if binary.Read(c, binary.BigEndian, &n) != nil {
					return
				}
				q := make([]byte, n)
				io.ReadFull(c, q)
				end := 12
				for q[end] != 0 {
					end += int(q[end]) + 1
				}
				r := append([]byte{q[0], q[1], 0x81, 0x80, 0, 1, 0, 1, 0, 0, 0, 0}, q[12:end+5]...)
				r = append(r, 0xc0, 12, 0, 1, 0, 1, 0, 0, 0, 60, 0, 4, 192, 0, 2, 7)
				c.Write(append(binary.BigEndian.AppendUint16(nil, uint16(len(r))), r...))
			}()
		}
	}()
	_, tlsPort, _ = net.SplitHostPort(l.Addr().String())
	tlsRoots = x509.NewCertPool()
	tlsRoots.AddCert(h.Certificate())
	defer func() { tlsPort, tlsRoots = "853", nil }()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := lookup(ctx, &Probe{Target: "127.0.0.1", TLS: true, name: "example.com"}); err != nil {
		t.Error(err)
	}
	if lookup(ctx, &Probe{Target: "127.0.0.1", TLS: true, name: "dns.quad9.net"}) == nil {
		t.Error("a certificate for another name was accepted")
	}
}
