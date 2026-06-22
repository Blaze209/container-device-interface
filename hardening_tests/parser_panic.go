package main

import (
	"fmt"
	"os"
	"tags.cncf.io/container-device-interface/pkg/parser"
)

func main() {
	fmt.Println("Testing ValidateVendorName with single character 'A'...")
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("RECOVERED FROM PANIC: %v\n", r)
			os.Exit(1)
		}
	}()
	err := parser.ValidateVendorName("A")
	if err != nil {
		fmt.Printf("Expected error or success, got error: %v\n", err)
	} else {
		fmt.Println("Success (unexpectedly, if it didn't panic and didn't fail)")
	}
}
