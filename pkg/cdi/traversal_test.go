package cdi

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	cdispecs "tags.cncf.io/container-device-interface/specs-go"
)

func TestPathTraversal(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "cdi-test-")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	specDir := filepath.Join(tmpDir, "spec-dir")
	err = os.Mkdir(specDir, 0755)
	require.NoError(t, err)

	cache, err := NewCache(WithSpecDirs(specDir), WithAutoRefresh(false))
	require.NoError(t, err)

	spec := &cdispecs.Spec{
		Version: "0.4.0",
		Kind:    "vendor.com/device",
		Devices: []cdispecs.Device{
			{
				Name: "dev1",
				ContainerEdits: cdispecs.ContainerEdits{
					Env: []string{"FOO=BAR"},
				},
			},
		},
	}

	// Attempt to write outside specDir
	traversalName := "../traversal.json"
	err = cache.WriteSpec(spec, traversalName)
	require.NoError(t, err)

	traversalPath := filepath.Join(tmpDir, "traversal.json")
	_, err = os.Stat(traversalPath)
	require.NoError(t, err, "File should have been written outside specDir")

	// Attempt to remove outside specDir
	err = cache.RemoveSpec(traversalName)
	require.NoError(t, err)

	_, err = os.Stat(traversalPath)
	require.Error(t, err, "File should have been removed from outside specDir")
}
