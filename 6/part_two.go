package main

import (
	"fmt"
	"os"
	"strings"
)

type pt struct {
	x, y int
}

// place lights into grid
func reconstruct(p map[int][]int, corners []int) map[int]pt {
	origin := corners[0]
	d := make(map[int]int)
	d[origin] = 0
	find(p, d, origin, 0)

	op := origin
	for _, c := range corners {
		if d[c] > d[op] {
			op = c
		}
	}
	side := d[op] / 2

	axis := 0
	for _, c := range corners {
		if c != origin && c != op {
			axis = c
		}
	}
	da := make(map[int]int)
	da[axis] = 0
	find(p, da, axis, 0)

	pos := make(map[int]pt, len(p))
	for id := range p {
		s := d[id]           // x + y
		dif := side - da[id] // x - y
		pos[id] = pt{(s + dif) / 2, (s - dif) / 2}
	}
	return pos
}

// apply one of the 8 rotations/reflections, based on k
func transform(k, x, y int) (int, int) {
	if k&4 != 0 {
		x, y = y, x
	}
	if k&2 != 0 {
		x = -x
	}
	if k&1 != 0 {
		y = -y
	}
	return x, y
}

// line up lights 1, 2, 3 and prints light 2026
func orient(p1, p2, p3, target pt) {
	for k := 0; k < 8; k++ {
		ax, ay := transform(k, p1.x, p1.y)
		dx, dy := 47-ax, 30-ay
		bx, by := transform(k, p2.x, p2.y)
		cx, cy := transform(k, p3.x, p3.y)
		if bx+dx == 29 && by+dy == 59 && cx+dx == 56 && cy+dy == 35 {
			ex, ey := transform(k, target.x, target.y)
			fmt.Printf("%d,%d\n", ex+dx, ey+dy)
			return
		}
	}
}

func partTwo() {
	f := must(os.ReadFile("input.txt"))
	paths := createPaths(strings.Split(string(f), "\n"))
	corners := findCorners(paths)

	pos := reconstruct(paths, corners)
	orient(pos[1], pos[2], pos[3], pos[2026])
}
