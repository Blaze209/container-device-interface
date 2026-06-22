package main

import (
	"fmt"
	"os"
	"tags.cncf.io/container-device-interface/pkg/cdi"
)

func main() {
	// Create a large file that IS valid YAML but very large
	path := "large_spec.yaml"
	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	f.WriteString("cdiVersion: 0.6.0\nkind: vendor.com/device\ndevices:\n")
	for i := 0; i < 1000000; i++ {
		fmt.Fprintf(f, "  - name: dev%d\n    containerEdits: { env: [\"FOO=BAR\"] }\n", i)
	}
	f.Close()
	defer os.Remove(path)

	info, _ := os.Stat(path)
	fmt.Printf("Attempting to read %d MB spec file...\n", info.Size()/(1024*1024))

	_, err = cdi.ReadSpec(path, 0)
	if err != nil {
		fmt.Printf("Got error: %v\n", err)
	} else {
		fmt.Println("VULNERABLE: Successfully read very large file! (Resource exhaustion risk)")
	}
}
