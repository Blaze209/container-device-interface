package main

import (
	"fmt"
	"strings"
	"tags.cncf.io/container-device-interface/pkg/parser"
)

func main() {
	tests := []struct {
		name  string
		input string
	}{
		{"Empty string", ""},
		{"Zero value", "\x00"},
		{"Large input", strings.Repeat("a", 10*1024*1024)}, // 10MB
		{"Invalid UTF-8", "vendor/class=name\xff"},
		{"Malformed structure 1", "vendor/class"},
		{"Malformed structure 2", "vendor="},
		{"Malformed structure 3", "/="},
		{"Massive vendor", strings.Repeat("v", 1024*1024) + "/class=name"},
		{"Massive class", "vendor/" + strings.Repeat("c", 1024*1024) + "=name"},
		{"Massive name", "vendor/class=" + strings.Repeat("n", 1024*1024)},
	}

	for _, tc := range tests {
		fmt.Printf("Testing %s...\n", tc.name)
		v, c, n, err := parser.ParseQualifiedName(tc.input)
		if err != nil {
			fmt.Printf("  Error: %v\n", err)
		} else {
			fmt.Printf("  Success: v=%q, c=%q, n=%q\n", v, c, n)
		}
	}
}
