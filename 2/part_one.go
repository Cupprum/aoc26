package main

import (
	"fmt"
	"os"
	"strings"
)

func calc(ns []int) {
	dt := 0
	c := 1

	for _, f := range ns {
		d := (f - c) % 6
		c = f
		if d <= 0 {
			d += 6
		}
		dt += d
	}
	fmt.Println(dt)
}

func partOne() {
	f := must(os.ReadFile("input.txt"))
	input := strings.Split(string(f), "")

	ns := []int{}
	for _, char := range input {
		var n int
		switch char {
		case "r":
			n = 1
		case "o":
			n = 2
		case "y":
			n = 3
		case "g":
			n = 4
		case "b":
			n = 5
		case "v":
			n = 6
		}
		ns = append(ns, n)
	}

	calc(ns)
}
