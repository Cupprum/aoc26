package main

import (
	"fmt"
	"os"
	"strings"
)

type pos struct{ x, y int }

func inGrid(m []string, p pos) bool {
	return p.y >= 0 && p.y < len(m) && p.x >= 0 && p.x < len(m[0])
}

func check2(m []string, c1, c3 pos) bool {
	dx := c3.x - c1.x
	dy := c3.y - c1.y
	// If falls inbetween cells
	if (dx+dy)%2 != 0 {
		return false
	}
	// Calculate the other corners
	c2 := pos{(c1.x + c3.x - dy) / 2, (c1.y + c3.y + dx) / 2}
	c4 := pos{(c1.x + c3.x + dy) / 2, (c1.y + c3.y - dx) / 2}
	if !inGrid(m, c2) || !inGrid(m, c4) {
		return false
	}
	return m[c2.y][c2.x] == '#' && m[c4.y][c4.x] == '#'
}

func partTwo() {
	f := must(os.ReadFile("input.txt"))
	m := strings.Split(string(f), "\n")

	ps := []pos{}
	for y := 0; y < len(m); y++ {
		for x := 0; x < len(m[0]); x++ {
			if m[y][x] == '#' {
				ps = append(ps, pos{x, y})
			}
		}
	}

	c := 0
	for i1 := 0; i1 < len(ps); i1++ {
		for i2 := i1 + 1; i2 < len(ps); i2++ {
			if check2(m, ps[i1], ps[i2]) {
				c++
			}
		}
	}

	// Each square is found twice because of diagonals
	fmt.Println(c / 2)
}
