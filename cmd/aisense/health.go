package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"

	"aisense/internal/engine"
)

// health asks the admin page of this machine for something only the service
// behind it can answer. update.sh tries a new version with it.
func health(args []string) error {
	fs := flag.NewFlagSet("health", flag.ContinueOnError)
	file := fs.String("config", engine.DefaultPaths().Config, "configuration file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	// Only the port is read: the rest may be of another version.
	var c struct {
		Web struct {
			Port int `json:"port"`
		} `json:"web"`
	}
	b, err := os.ReadFile(*file)
	if err == nil {
		err = json.Unmarshal(b, &c)
	}
	if err != nil {
		return err
	}
	if c.Web.Port == 0 {
		c.Web.Port = 8443
	}
	ctx, end := context.WithTimeout(context.Background(), 10*time.Second)
	defer end()
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("https://127.0.0.1:%d/api/logs", c.Web.Port), nil)
	if err != nil {
		return err
	}
	// The certificate is our own, and the question does not leave the machine.
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	a, err := client.Do(r)
	if err != nil {
		return err
	}
	a.Body.Close()
	if a.StatusCode != http.StatusUnauthorized { // "sign in first" comes from the service
		return fmt.Errorf("the admin page answered %s", a.Status)
	}
	return nil
}
