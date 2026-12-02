package main

import (
	"os"
	"strings"
)

func partTwo() {
	input := string(must(os.ReadFile("input.txt")))

	ns := []int{}
	for _, p := range []struct {
		c string
		n int
	}{
		{"r", 1},
		{"v", 6},
		{"b", 5},
		{"g", 4},
		{"y", 3},
		{"o", 2},
	} {
		for i := 0; i < strings.Count(input, p.c); i++ {
			ns = append(ns, p.n)
		}
	}

	calc(ns)
}
