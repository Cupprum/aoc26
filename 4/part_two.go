package main

import (
	"fmt"
	"os"
	"strings"
)

func partTwo() {
	f := must(os.ReadFile("input.txt"))
	cd := strings.ReplaceAll(string(f), "\n", "")

	fmt.Println(minP(cd))

}
