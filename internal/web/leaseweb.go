package web

import (
	"context"
	"net"
	"net/netip"
	"sync"
	"time"
)

// Which machines of the leases have a web page, so that it can be opened from
// the list. Only private addresses a lease was given for are tried.

var webPorts = []struct{ port, scheme string }{{"80", "http"}, {"443", "https"}}

var dialWeb = (&net.Dialer{}).DialContext

func findWeb(ctx context.Context, rows []leaseRow) {
	ctx, end := context.WithTimeout(ctx, 3*time.Second)
	defer end()
	var wg sync.WaitGroup
	var mu sync.Mutex
	room := make(chan struct{}, 64)
	for i := range rows {
		a, err := netip.ParseAddr(rows[i].IP)
		if err != nil || !a.Is4() || !a.IsPrivate() {
			continue
		}
		for _, p := range webPorts {
			wg.Add(1)
			room <- struct{}{}
			go func() {
				defer func() { <-room; wg.Done() }()
				one, done := context.WithTimeout(ctx, 400*time.Millisecond)
				defer done()
				c, err := dialWeb(one, "tcp", net.JoinHostPort(a.String(), p.port))
				if err != nil {
					return
				}
				c.Close()
				mu.Lock()
				defer mu.Unlock()
				rows[i].Online = true                        // it has just answered
				if rows[i].Web == "" || p.scheme == "http" { // plain first: many devices have a broken https
					rows[i].Web = p.scheme
				}
			}()
		}
	}
	wg.Wait()
}
