package main

import (
	"fmt"
	"os"
	"strings"
)

func check(m []string, x, y, xMax, yMax int) int {
	d := 1
	c := 0
	for x+d < xMax && y+d < yMax {
		if m[y][x+d] == '#' && m[y+d][x] == '#' && m[y+d][x+d] == '#' {
			c += 1
		}
		d += 1
	}
	return c
}

func partOne() {
	f := must(os.ReadFile("input.txt"))
	m := strings.Split(string(f), "\n")

	c := 0
	xMax := len(m[0])
	yMax := len(m)
	for y := 0; y < yMax; y++ {
		for x := 0; x < xMax; x++ {
			if m[y][x] == '#' {
				c += check(m, x, y, xMax, yMax)
			}
		}
	}
	fmt.Println(c)
}
