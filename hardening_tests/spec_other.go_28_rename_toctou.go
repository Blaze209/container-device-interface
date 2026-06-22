package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// Since we are on Linux in this environment, we can't easily run the spec_other.go code
// which is !linux. This test conceptually demonstrates the TOCTOU in renameIn by
// simulating its logic.

func main() {
	tmpDir, _ := os.MkdirTemp("", "toctou-test")
	defer os.RemoveAll(tmpDir)

	src := filepath.Join(tmpDir, "src")
	dst := filepath.Join(tmpDir, "dst")

	os.WriteFile(src, []byte("new data"), 0644)
	os.WriteFile(dst, []byte("old data"), 0644)

	// Simulated renameIn with overwrite=false
	overwrite := false

	fmt.Println("Starting conceptual TOCTOU demonstration...")

	// 1. os.Stat(dst)
	_, err := os.Stat(dst)
	if err == nil && !overwrite {
		fmt.Println("Stat found dst exists, would return error")
		// In a real TOCTOU, dst might be deleted HERE by another process
	}

	// 2. os.Rename(src, dst)
	// If dst was deleted between Stat and Rename, Rename succeeds, which is
	// technically fine for 'rename-if-not-exists' but we wanted to fail if
	// it existed AT THE START.

	fmt.Println("On non-Linux systems, renameIn lacks atomic RENAME_NOREPLACE.")
}
