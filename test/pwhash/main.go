// Command pwhash prints a password hash for test configs.
package main

import (
	"fmt"
	"os"

	"aisense/internal/users"
)

func main() {
	h, err := users.Hash(os.Args[1])
	if err != nil {
		panic(err)
	}
	fmt.Print(h)
}
