package main

import (
	"fmt"
	"tags.cncf.io/container-device-interface/pkg/cdi"
	cdispec "tags.cncf.io/container-device-interface/specs-go"
)

func main() {
	tests := []struct {
		name  string
		mount *cdispec.Mount
	}{
		{"Path traversal host", &cdispec.Mount{HostPath: "/etc/shadow", ContainerPath: "/tmp/shadow"}},
		{"Path traversal container", &cdispec.Mount{HostPath: "/tmp/foo", ContainerPath: "/../../etc/shadow"}},
		{"Symlink host", &cdispec.Mount{HostPath: "/dev/stdout", ContainerPath: "/tmp/stdout"}},
	}

	for _, tc := range tests {
		fmt.Printf("Validating mount %s...\n", tc.name)
		m := &cdi.Mount{Mount: tc.mount}
		err := m.Validate()
		if err != nil {
			fmt.Printf("  Blocked: %v\n", err)
		} else {
			fmt.Println("  BYPASS: Mount is considered valid")
		}
	}

	dnTests := []struct {
		name string
		dn   *cdispec.DeviceNode
	}{
		{"Path traversal device", &cdispec.DeviceNode{Path: "/../../dev/sda"}},
		{"Relative device path", &cdispec.DeviceNode{Path: "dev/sda"}},
	}

	for _, tc := range dnTests {
		fmt.Printf("Validating device node %s...\n", tc.name)
		d := &cdi.DeviceNode{DeviceNode: tc.dn}
		err := d.Validate()
		if err != nil {
			fmt.Printf("  Blocked: %v\n", err)
		} else {
			fmt.Println("  BYPASS: Device node is considered valid")
		}
	}
}
