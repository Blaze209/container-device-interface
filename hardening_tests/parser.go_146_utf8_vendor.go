package main

import (
	"fmt"
	"tags.cncf.io/container-device-interface/pkg/parser"
)

func main() {
	// "ënd" starts with 0xc3 0xab. name[0] is 0xc3.
	// IsLetter(0xc3) is false.
	name := "ënd"
	err := parser.ValidateVendorName(name)
	if err != nil {
		fmt.Printf("Result for %q: %v\n", name, err)
	} else {
		fmt.Printf("Unexpected success for %q\n", name)
	}

	// "vendör" ends with 0xab. name[len-1] is 0xab.
	// IsAlphaNumeric(0xab) is false.
	name = "vendör"
	err = parser.ValidateVendorName(name)
	if err != nil {
		fmt.Printf("Result for %q: %v\n", name, err)
	} else {
		fmt.Printf("Unexpected success for %q\n", name)
	}
}
