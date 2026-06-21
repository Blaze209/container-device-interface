package cdi

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestCacheRace(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "cdi-race")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	cache, _ := NewCache(WithSpecDirs(tmpDir))

	var wg sync.WaitGroup
	numGoroutines := 10
	iterations := 100

	wg.Add(numGoroutines * 2)

	// Goroutines for writing specs
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				specName := fmt.Sprintf("spec-%d-%d.json", id, j)
				specPath := filepath.Join(tmpDir, specName)
				content := fmt.Sprintf(`{"cdiVersion": "0.6.0", "kind": "vendor.com/device%d", "devices": [{"name": "dev%d"}]}`, id, j)
				os.WriteFile(specPath, []byte(content), 0644)
			}
		}(i)
	}

	// Goroutines for refreshing and reading
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				cache.Refresh()
				cache.ListDevices()
				cache.ListVendors()
			}
		}(i)
	}

	wg.Wait()
}
