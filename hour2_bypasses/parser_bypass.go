package main

import (
	"fmt"
	"tags.cncf.io/container-device-interface/pkg/parser"
)

func main() {
	tests := []struct {
		name  string
		input string
	}{
		{"Path traversal in vendor", "vendor/../../etc/passwd/class=name"},
		{"Null byte in vendor", "vendor\x00/class=name"},
		{"Space in vendor", "ven dor/class=name"},
		{"Special chars in name", "vendor/class=name;rm -rf /"},
		{"Backticks in name", "vendor/class=`id`"},
		{"Path traversal in name", "vendor/class=../../etc/shadow"},
		{"Deeply nested", "vendor/class=a/b/c/d/e/f"},
	}

	for _, tc := range tests {
		fmt.Printf("Testing bypass %s (%q)...\n", tc.name, tc.input)
		v, c, n, err := parser.ParseQualifiedName(tc.input)
		if err != nil {
			fmt.Printf("  Blocked: %v\n", err)
		} else {
			fmt.Printf("  BYPASS: v=%q, c=%q, n=%q\n", v, c, n)
		}
	}
}
