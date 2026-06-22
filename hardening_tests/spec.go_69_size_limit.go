package main

import (
	"fmt"
	"os"
	"tags.cncf.io/container-device-interface/pkg/cdi"
)

func main() {
	// Create a large file
	largeFile := "large_spec.json"
	f, _ := os.Create(largeFile)
	// Write 11MB (assuming 10MB is the limit we want to test)
	data := make([]byte, 1024*1024)
	for i := 0; i < 11; i++ {
		f.Write(data)
	}
	f.Close()
	defer os.Remove(largeFile)

	fmt.Println("Attempting to read 11MB spec file...")
	spec, err := cdi.ReadSpec(largeFile, 0)
	if err != nil {
		fmt.Printf("ReadSpec returned error (Expected for hardening): %v\n", err)
	} else {
		fmt.Printf("ReadSpec unexpectedly succeeded for large file. Spec kind: %s\n", spec.Kind)
	}
}
