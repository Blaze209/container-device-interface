package main

import (
	"fmt"
	"os"
	"path/filepath"
	"tags.cncf.io/container-device-interface/pkg/cdi"
)

func main() {
	tmpDir, _ := os.MkdirTemp("", "cdi-perm")
	defer os.RemoveAll(tmpDir)

	// Create a spec file outside the spec dir
	secretDir, _ := os.MkdirTemp("", "cdi-secret")
	defer os.RemoveAll(secretDir)

	secretSpec := filepath.Join(secretDir, "secret.json")
	os.WriteFile(secretSpec, []byte(`{"cdiVersion": "0.6.0", "kind": "vendor.com/secret", "devices": [{"name": "hide"}]}`), 0644)

	// Try to load it using path traversal in spec dir
	traversalDir := tmpDir + "/../../../../../../../../" + secretDir
	fmt.Printf("Testing spec dir traversal with: %s\n", traversalDir)

	cache, _ := cdi.NewCache(cdi.WithSpecDirs(traversalDir))
	devices := cache.ListDevices()

	found := false
	for _, d := range devices {
		if d == "vendor.com/secret=hide" {
			found = true
			break
		}
	}

	if found {
		fmt.Println("  BYPASS: Successfully loaded spec from outside spec dir via traversal")
	} else {
		fmt.Println("  Blocked: Could not load spec via traversal")
	}

	// Test symlink in spec dir
	fmt.Println("Testing symlink in spec dir...")
	linkPath := filepath.Join(tmpDir, "link.json")
	os.Symlink(secretSpec, linkPath)

	cache2, _ := cdi.NewCache(cdi.WithSpecDirs(tmpDir))
	devices2 := cache2.ListDevices()
	found2 := false
	for _, d := range devices2 {
		if d == "vendor.com/secret=hide" {
			found2 = true
			break
		}
	}

	if found2 {
		fmt.Println("  BYPASS: Successfully loaded spec via symlink")
	} else {
		fmt.Println("  Blocked: Could not load spec via symlink")
	}
}
