package main

import (
	"fmt"
	"os"
	"tags.cncf.io/container-device-interface/pkg/parser"
)

func main() {
	fmt.Println("Testing ValidateVendorName with multi-byte character 'A😊Z'...")
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("RECOVERED FROM PANIC: %v\n", r)
			os.Exit(1)
		}
	}()
	// 'A' is 1 byte, '😊' is 4 bytes, 'Z' is 1 byte.
	// Total bytes: 6.
	// validateVendorOrClassName will try name[1 : len(name)-1] -> name[1 : 5]
	// This slice will include parts of '😊'.
	// Then it iterates over string(name[1:5]).
	// This might not panic but it's definitely incorrect logic for "valid characters".
	err := parser.ValidateVendorName("A😊Z")
	if err != nil {
		fmt.Printf("Got error: %v\n", err)
	} else {
		fmt.Println("Success (unexpected, as 😊 is not allowed)")
	}
}
