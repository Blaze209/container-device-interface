package main

import (
	"fmt"
	"tags.cncf.io/container-device-interface/pkg/cdi"
)

func main() {
	env := []string{"FOO\x00=BAR"}
	err := cdi.ValidateEnv(env)
	if err != nil {
		fmt.Printf("Result for %q: %v\n", env[0], err)
	} else {
		fmt.Printf("VULNERABILITY: %q accepted by ValidateEnv\n", env[0])
	}
}
