package activity

import (
	"crypto/tls"
	"encoding/binary"
	"net"
	"testing"
)

// The first message of a real TLS client, put in a packet.
func TestHello(t *testing.T) {
	a, b := net.Pipe()
	go tls.Client(a, &tls.Config{ServerName: "WWW.Example.com", CurvePreferences: []tls.CurveID{tls.X25519}}).Handshake()
	msg := make([]byte, 4096)
	n, err := b.Read(msg)
	a.Close()
	b.Close()
	if err != nil {
		t.Fatal(err)
	}
	ip := make([]byte, 40)
	ip[0], ip[9], ip[20+12] = 0x45, 6, 5<<4
	copy(ip[12:], []byte{192, 168, 1, 5, 203, 0, 113, 7})
	binary.BigEndian.PutUint16(ip[22:], 443)
	p := append(ip, msg[:n]...)
	client, server, name, ok := hello(p)
	if !ok || name != "www.example.com" || client.String() != "192.168.1.5" || server.String() != "203.0.113.7" {
		t.Fatal(client, server, name, ok)
	}
	for i := range p { // cut anywhere, it must only give up
		hello(p[:i])
	}
}
