package main

import (
	"fmt"
	"tags.cncf.io/container-device-interface/pkg/cdi"
	cdispec "tags.cncf.io/container-device-interface/specs-go"
	oci "github.com/opencontainers/runtime-spec/specs-go"
)

func main() {
	fmt.Println("Testing mount sorting logic...")

	mounts := []*cdispec.Mount{
		{ContainerPath: "/a/b/c", HostPath: "/tmp/abc"},
		{ContainerPath: "/a/b", HostPath: "/tmp/ab"},
		{ContainerPath: "/a", HostPath: "/tmp/a"},
		{ContainerPath: "/", HostPath: "/tmp/root"},
	}

	edits := &cdi.ContainerEdits{
		ContainerEdits: &cdispec.ContainerEdits{
			Mounts: mounts,
		},
	}

	spec := &oci.Spec{}
	err := edits.Apply(spec)
	if err != nil {
		fmt.Printf("Apply error: %v\n", err)
		return
	}

	fmt.Println("Sorted mounts (destination):")
	for _, m := range spec.Mounts {
		fmt.Printf("  %s\n", m.Destination)
	}

	fmt.Println("\nTesting additional GIDs deduplication (if any)...")
	edits2 := &cdi.ContainerEdits{
		ContainerEdits: &cdispec.ContainerEdits{
			AdditionalGIDs: []uint32{1000, 1000, 2000, 1000},
		},
	}
	spec2 := &oci.Spec{
		Process: &oci.Process{},
	}
	edits2.Apply(spec2)
	fmt.Printf("Additional GIDs: %v\n", spec2.Process.User.AdditionalGids)
}
