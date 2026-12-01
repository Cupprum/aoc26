package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func partOne() {
	f := must(os.ReadFile("input.txt"))
	input := strings.Split(string(f), "\n")

	m := make(map[int]int)

	for _, n := range input {
		v := must(strconv.Atoi(n))
		m[v]++
	}

	h := top3(m)
	fmt.Println(h[0] * h[1] * h[2])
}

func top3(m map[int]int) []int {
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b int) int {
		if m[a] != m[b] {
			return m[b] - m[a] // higher value first
		}
		return a - b // tie: smaller key first
	})
	if len(keys) > 3 {
		keys = keys[:3]
	}
	return keys
}

func must[T any](a T, err error) T {
	if err != nil {
		panic(err)
	}
	return a
}
