package main

import (
	"fmt"
	"tags.cncf.io/container-device-interface/pkg/cdi"
	cdispec "tags.cncf.io/container-device-interface/specs-go"
	"strings"
)

func main() {
	tests := []struct {
		name  string
		edits *cdispec.ContainerEdits
	}{
		{"Empty edits", &cdispec.ContainerEdits{}},
		{"Invalid Env", &cdispec.ContainerEdits{Env: []string{"INVALID"}}},
		{"Invalid Hook", &cdispec.ContainerEdits{Hooks: []*cdispec.Hook{{HookName: "invalid"}}}},
		{"Invalid Mount", &cdispec.ContainerEdits{Mounts: []*cdispec.Mount{{HostPath: ""}}}},
		{"Invalid IntelRdt", &cdispec.ContainerEdits{IntelRdt: &cdispec.IntelRdt{ClosID: "invalid/closid"}}},
		{"Oversized Env", &cdispec.ContainerEdits{Env: []string{"K=" + strings.Repeat("v", 1024*1024)}}},
	}

	for _, tc := range tests {
		fmt.Printf("Validating %s...\n", tc.name)
		e := &cdi.ContainerEdits{ContainerEdits: tc.edits}
		err := e.Validate()
		if err != nil {
			fmt.Printf("  Error: %v\n", err)
		} else {
			fmt.Println("  Valid")
		}
	}
}
