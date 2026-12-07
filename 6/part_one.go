package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func createPaths(lines []string) map[int][]int {
	paths := make(map[int][]int)
	for _, line := range lines {
		parts := strings.Split(line, "-")
		k := must(strconv.Atoi(parts[0]))
		vals := strings.Split(parts[1], ",")
		for _, val := range vals {
			v := must(strconv.Atoi(val))
			if !slices.Contains(paths[k], v) {
				paths[k] = append(paths[k], v)
			}
			if !slices.Contains(paths[v], k) {
				paths[v] = append(paths[v], k)
			}
		}
	}
	return paths
}

func findCorners(paths map[int][]int) []int {
	c := []int{}
	for k, v := range paths {
		if len(v) == 2 {
			c = append(c, k)
		}
	}
	return c
}

func find(paths map[int][]int, dist map[int]int, curr int, depth int) {
	for _, v := range paths[curr] {
		dv, ok := dist[v]
		if !ok || dv > depth+1 {
			dist[v] = depth + 1
			find(paths, dist, v, depth+1)
		}
	}
}

func findDistances(paths map[int][]int, start int, corners []int) bool {
	d := make(map[int]int)
	d[start] = 0
	find(paths, d, start, 0)

	if d[corners[0]] == d[corners[1]] && d[corners[1]] == d[corners[2]] && d[corners[2]] == d[corners[3]] {
		return true
	}
	return false
}

func partOne() {
	f := must(os.ReadFile("input.txt"))
	lines := strings.Split(string(f), "\n")

	paths := createPaths(lines)
	corners := findCorners(paths)

	for k := range paths {
		if findDistances(paths, k, corners) {
			fmt.Println(k)
			break
		}
	}
}
