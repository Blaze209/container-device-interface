package cdi

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSymlinkFollowing(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "cdi-symlink-test-")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	specDir := filepath.Join(tmpDir, "spec-dir")
	err = os.Mkdir(specDir, 0755)
	require.NoError(t, err)

	outsideDir := filepath.Join(tmpDir, "outside")
	err = os.Mkdir(outsideDir, 0755)
	require.NoError(t, err)

	specContent := `{
		"cdiVersion": "0.4.0",
		"kind": "vendor.com/device",
		"devices": [
			{
				"name": "dev1",
				"containerEdits": {
					"env": ["FOO=BAR"]
				}
			}
		]
	}`
	outsideSpecPath := filepath.Join(outsideDir, "vendor.json")
	err = os.WriteFile(outsideSpecPath, []byte(specContent), 0644)
	require.NoError(t, err)

	// Create symlink in specDir pointing to outside spec
	err = os.Symlink(outsideSpecPath, filepath.Join(specDir, "symlinked.json"))
	require.NoError(t, err)

	cache, err := NewCache(WithSpecDirs(specDir), WithAutoRefresh(false))
	require.NoError(t, err)

	devices := cache.ListDevices()
	require.Contains(t, devices, "vendor.com/device=dev1", "Cache should have loaded the device via symlink")
    t.Log("Cache successfully loaded spec via symlink to outside directory")
}
