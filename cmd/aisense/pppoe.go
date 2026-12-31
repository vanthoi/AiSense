package main

import (
	"context"
	"encoding/json"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"aisense/internal/config"
	"aisense/internal/engine"
	"aisense/internal/heartbeat"
	"aisense/internal/pppoe"
	"aisense/internal/secret"
	"aisense/internal/users"
)

// dial runs the PPPoE client. It is a separate service so that restarting the
// web UI does not drop the Internet connection.
func dial(args []string) error {
	path := engine.DefaultPaths().PPPoE
	if len(args) > 0 {
		path = args[0]
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	hup, again := make(chan os.Signal, 1), make(chan struct{}, 1)
	signal.Notify(hup, syscall.SIGHUP)
	go func() {
		for range hup {
			again <- struct{}{}
		}
	}()
	go heartbeat.Run(ctx, func() bool { return true })
	return pppoe.RunAll(ctx, func() ([]pppoe.Config, error) { return connections(path) }, again)
}

// dialIn runs the PPPoE server, a service of its own like the client.
func dialIn(args []string) error {
	dir := filepath.Join(filepath.Dir(engine.DefaultPaths().Config), "pppoe-server")
	if len(args) > 0 {
		dir = args[0]
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	b, err := os.ReadFile(filepath.Join(dir, "server.json"))
	if err != nil {
		return err
	}
	var cfg pppoe.ServerConfig
	if err := json.Unmarshal(b, &cfg); err != nil {
		return err
	}
	if err := secret.Load(secret.Path(filepath.Dir(dir)), false); err != nil {
		return err
	}
	if x := cfg.Server; x != nil {
		for _, s := range []*string{&x.Secret, &x.BindPass} {
			if *s, err = secret.Open(config.AuthSecretPurpose, *s); err != nil {
				return err
			}
		}
	}
	accounts := pppoe.Accounts{Password: users.Matches, List: func() ([]pppoe.Account, error) {
		var l []pppoe.Account
		b, err := os.ReadFile(filepath.Join(dir, "accounts.json"))
		if err == nil {
			err = json.Unmarshal(b, &l)
		}
		for i := range l {
			if err == nil {
				l[i].Password, err = secret.Open(users.PPPoEPurpose, l[i].Password)
			}
		}
		return l, err
	}}
	go heartbeat.Run(ctx, func() bool { return true })
	return pppoe.Serve(ctx, cfg, accounts, pppoe.StatusPath)
}

func connections(path string) ([]pppoe.Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	l, err := pppoe.Parse(b)
	if err != nil {
		return nil, err
	}
	loaded := false
	for k := range l {
		c := &l[k]
		if secret.Sealed(c.Password) {
			if !loaded {
				if err := secret.Load(secret.Path(filepath.Dir(path)), false); err != nil {
					return nil, err
				}
				loaded = true
			}
			if c.Password, err = config.OpenPPPoE(c.Password); err != nil {
				return nil, err
			}
		}
		if d := os.Getenv("STATE_DIRECTORY"); d != "" { // set by systemd
			c.Memory = filepath.Join(d, "session.json")
			if c.Name != config.PPPDevice {
				c.Memory = filepath.Join(d, "session-"+c.Name+".json")
			}
		}
	}
	return l, nil
}
