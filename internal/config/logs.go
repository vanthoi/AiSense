package config

import (
	"fmt"
	"net"
	"slices"
	"strconv"
	"time"
)

// LogSettings is how long logs are kept, how they are shown and where else
// they go.
type LogSettings struct {
	Days        int  `json:"days,omitempty"`   // 0: until the space is used
	MaxMB       int  `json:"max_mb,omitempty"` // 0: what the system chooses
	Lines       int  `json:"lines,omitempty"`  // shown on a page; 0 is 500
	OldestFirst bool `json:"oldest_first,omitempty"`
	// FlushSeconds is how often new firewall log lines go to the disk; 0 is 5.
	FlushSeconds int      `json:"flush_seconds,omitempty"`
	Remote       []string `json:"remote,omitempty"` // syslog servers, host or host:port
	RemoteTCP    bool     `json:"remote_tcp,omitempty"`
	Send         []string `json:"send,omitempty"` // firewall | system
}

// FlushEvery is how long a firewall log line may wait in memory.
func (l LogSettings) FlushEvery() time.Duration {
	if l.FlushSeconds == 0 {
		return 5 * time.Second
	}
	return time.Duration(l.FlushSeconds) * time.Second
}

func (l LogSettings) ShownLines() int {
	if l.Lines == 0 {
		return 500
	}
	return l.Lines
}

// SyslogServer is where to send for one entry of Remote.
func SyslogServer(s string) (string, error) {
	host, port, err := net.SplitHostPort(s)
	if err != nil {
		host, port = s, "514"
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 || (Domain(host) == "" && !isIP(host)) {
		return "", fmt.Errorf("logs: %q is not a server such as 192.168.1.10 or log.example.com:514", s)
	}
	return net.JoinHostPort(host, port), nil
}

func (c *Config) validateLogs() error {
	l := c.Logs
	if l.Days < 0 || l.Days > 3650 || l.MaxMB < 0 || l.MaxMB > 1<<20 || (l.MaxMB > 0 && l.MaxMB < 16) {
		return fmt.Errorf("logs: keep them up to 3650 days, in at least 16 MB")
	}
	if l.FlushSeconds < 0 || l.FlushSeconds > 600 {
		return fmt.Errorf("logs: write the firewall log every 1 to 600 seconds")
	}
	if l.Lines != 0 && (l.Lines < 50 || l.Lines > 5000) {
		return fmt.Errorf("logs: show between 50 and 5000 lines")
	}
	if len(l.Remote) > 3 {
		return fmt.Errorf("logs: at most 3 servers")
	}
	for _, s := range l.Remote {
		if _, err := SyslogServer(s); err != nil {
			return err
		}
	}
	for _, s := range l.Send {
		if !slices.Contains([]string{"firewall", "system"}, s) {
			return fmt.Errorf("logs: unknown kind %q", s)
		}
	}
	return nil
}
