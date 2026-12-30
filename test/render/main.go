// Prints the network files for a config as JSON, for tests on real machines.
package main

import (
	"encoding/json"
	"os"

	"aisense/internal/compile"
	"aisense/internal/config"
)

func main() {
	b, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	c, err := config.Parse(b)
	if err == nil {
		err = c.Validate()
	}
	if err != nil {
		panic(err)
	}
	json.NewEncoder(os.Stdout).Encode(map[string]any{"netplan": compile.Netplan(c), "networkd": compile.NetworkdDropIns(c), "dnsmasq": compile.Dnsmasq(c), "pppoe": compile.PPPoE(c)})
}
