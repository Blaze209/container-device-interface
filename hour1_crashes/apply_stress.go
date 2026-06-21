package main

import (
	"fmt"
	"tags.cncf.io/container-device-interface/pkg/cdi"
	cdispec "tags.cncf.io/container-device-interface/specs-go"
	oci "github.com/opencontainers/runtime-spec/specs-go"
)

func main() {
	edits := &cdi.ContainerEdits{
		ContainerEdits: &cdispec.ContainerEdits{
			Env: []string{"FOO=BAR"},
			DeviceNodes: []*cdispec.DeviceNode{
				{Path: "/dev/null"},
			},
		},
	}

	spec := &oci.Spec{
		Process: &oci.Process{
			User: oci.User{UID: 1000, GID: 1000},
		},
	}

	fmt.Println("Applying edits to nil OCI Spec...")
	err := edits.Apply(nil)
	if err != nil {
		fmt.Printf("  Expected error: %v\n", err)
	}

	fmt.Println("Applying nil edits to OCI Spec...")
	var nilEdits *cdi.ContainerEdits
	err = nilEdits.Apply(spec)
	if err == nil {
		fmt.Println("  Success (no-op)")
	}

	fmt.Println("Applying edits with invalid device type...")
	invalidEdits := &cdi.ContainerEdits{
		ContainerEdits: &cdispec.ContainerEdits{
			DeviceNodes: []*cdispec.DeviceNode{
				{Path: "/dev/invalid", Type: "x"},
			},
		},
	}
	err = invalidEdits.Apply(spec)
	if err != nil {
		fmt.Printf("  Error: %v\n", err)
	} else {
		fmt.Println("  Success (unexpected?)")
	}
}
