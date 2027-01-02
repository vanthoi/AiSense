package web

import (
	"context"
	"errors"
	"net"
	"testing"

	"aisense/internal/sysinfo"
)

func TestFindWeb(t *testing.T) {
	old := dialWeb
	defer func() { dialWeb = old }()
	dialWeb = func(_ context.Context, _, addr string) (net.Conn, error) {
		switch addr {
		case "192.168.1.2:80", "192.168.1.3:80", "192.168.1.3:443", "192.168.1.5:443", "8.8.8.8:80":
			a, b := net.Pipe()
			b.Close()
			return a, nil
		}
		return nil, errors.New("closed")
	}
	var rows []leaseRow
	for _, ip := range []string{"192.168.1.2", "192.168.1.3", "192.168.1.4", "8.8.8.8", "fd00::1", "192.168.1.5"} {
		rows = append(rows, leaseRow{Lease: sysinfo.Lease{IP: ip}})
	}
	findWeb(context.Background(), rows)
	for i, want := range []string{"http", "http", "", "", "", "https"} {
		if rows[i].Web != want {
			t.Error(rows[i].IP, rows[i].Web, "want", want)
		}
	}
}
