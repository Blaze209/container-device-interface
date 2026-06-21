package main

import (
	"fmt"
	"os"
	"path/filepath"
	"tags.cncf.io/container-device-interface/pkg/cdi"
	"time"
)

func main() {
	tmpDir, err := os.MkdirTemp("", "cdi-test")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(tmpDir)

	fmt.Println("Creating cache with temp dir:", tmpDir)
	cache, err := cdi.NewCache(cdi.WithSpecDirs(tmpDir))
	if err != nil {
		fmt.Printf("Error creating cache: %v\n", err)
		return
	}

	fmt.Println("Refreshing empty cache...")
	err = cache.Refresh()
	if err != nil {
		fmt.Printf("Refresh error: %v\n", err)
	}

	fmt.Println("Adding malformed spec file...")
	malformedPath := filepath.Join(tmpDir, "malformed.json")
	os.WriteFile(malformedPath, []byte("{invalid json"), 0644)

	// Wait for fsnotify if auto-refresh is on (it is by default)
	time.Sleep(100 * time.Millisecond)

	fmt.Println("Refreshing cache with malformed spec...")
	err = cache.Refresh()
	if err != nil {
		fmt.Printf("Expected refresh error: %v\n", err)
	}

	fmt.Println("Testing cache with massive amount of spec dirs...")
	dirs := make([]string, 1000)
	for i := 0; i < 1000; i++ {
		dirs[i] = filepath.Join(tmpDir, fmt.Sprintf("dir%d", i))
		os.Mkdir(dirs[i], 0755)
	}

	cache2, _ := cdi.NewCache(cdi.WithSpecDirs(dirs...))
	fmt.Printf("Created cache with %d spec dirs\n", len(cache2.GetSpecDirectories()))
}
