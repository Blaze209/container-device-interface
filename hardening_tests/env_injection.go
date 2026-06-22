package main

import (
	"fmt"
	"tags.cncf.io/container-device-interface/pkg/cdi"
)

func main() {
	env := []string{"FOO=BAR\x00INJECTION"}
	fmt.Printf("Testing ValidateEnv with null byte in %q...\n", env[0])
	err := cdi.ValidateEnv(env)
	if err != nil {
		fmt.Printf("Got error: %v\n", err)
	} else {
		fmt.Println("VULNERABLE: Null byte accepted in environment variable")
	}
}
