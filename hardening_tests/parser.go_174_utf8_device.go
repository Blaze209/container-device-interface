package main

import (
	"fmt"
	"tags.cncf.io/container-device-interface/pkg/parser"
)

func main() {
	name := "dëv"
	err := parser.ValidateDeviceName(name)
	if err != nil {
		fmt.Printf("Result for %q: %v\n", name, err)
	} else {
		fmt.Printf("Unexpected success for %q\n", name)
	}
}
