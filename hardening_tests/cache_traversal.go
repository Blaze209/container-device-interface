package main

import (
	"fmt"
	"os"
	"path/filepath"
	"tags.cncf.io/container-device-interface/pkg/cdi"
	"tags.cncf.io/container-device-interface/specs-go"
)

func main() {
	tmpDir, _ := os.MkdirTemp("", "cdi-test")
	defer os.RemoveAll(tmpDir)

	cache, _ := cdi.NewCache(cdi.WithSpecDirs(tmpDir))

	spec := &specs.Spec{
		Version: "0.6.0",
		Kind:    "vendor.com/device",
		Devices: []specs.Device{
			{
				Name: "dev1",
				ContainerEdits: specs.ContainerEdits{
					Env: []string{"FOO=BAR"},
				},
			},
		},
	}

	traversalName := "../traversal.json"
	fmt.Printf("Attempting to write spec with name %q...\n", traversalName)
	err := cache.WriteSpec(spec, traversalName)
	if err != nil {
		fmt.Printf("Expected error or success, got: %v\n", err)
	}

	targetPath := filepath.Join(filepath.Dir(tmpDir), "traversal.json")
	if _, err := os.Stat(targetPath); err == nil {
		fmt.Printf("VULNERABLE: File written to %s\n", targetPath)
		os.Remove(targetPath)
	} else {
		fmt.Println("Safe: File not written outside spec dir")
	}

	// Test RemoveSpec traversal
	os.WriteFile(targetPath, []byte("{}"), 0644)
	fmt.Printf("Attempting to remove spec with name %q...\n", traversalName)
	cache.RemoveSpec(traversalName)
	if _, err := os.Stat(targetPath); os.IsNotExist(err) {
		fmt.Println("VULNERABLE: File removed outside spec dir")
	} else {
		fmt.Println("Safe: File not removed outside spec dir")
		os.Remove(targetPath)
	}
}
