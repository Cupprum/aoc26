package main

import (
	"fmt"
	"os"
	"strings"
)

func validP(code string, p int) bool {
	for i := 0; i < p; i++ {
		// If we find out that possition p+1 should be 'r',
		// mark it and verify all p+1 in one go
		var known byte = 'x'
		for j := i; j < len(code); j += p {
			if code[j] == '?' {
				continue
			}
			if known == 'x' {
				known = code[j]
			} else if known != code[j] {
				return false
			}
		}
	}
	return true
}

func minP(code string) int {
	// Iterate over periods and test them
	for p := 1; p <= len(code); p++ {
		if validP(code, p) {
			return p
		}
	}
	return len(code)
}

func partOne() {
	f := must(os.ReadFile("input.txt"))
	cds := strings.Split(string(f), "\n")

	c := 0
	for _, cd := range cds {
		c += minP(cd)
	}

	fmt.Println(c)
}
