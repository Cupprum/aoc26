package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func backspace(v int) int {
	return v / 10
}

func octal(v int) int {
	return must(strconv.Atoi(strconv.FormatInt(int64(v), 8)))
}

func div(v int) int {
	return v / 2
}

func replace(v, f, t int) int {
	return must(strconv.Atoi(strings.Replace(strconv.Itoa(v), strconv.Itoa(f), strconv.Itoa(t), -1)))
}

func add(v, f int) int {
	return must(strconv.Atoi(strconv.Itoa(v) + strconv.Itoa(f)))
}

func multiply(v, f int) int {
	return v * f
}

func solve(nums map[int]bool, ins []string, v, d, dmax int) {
	nums[v] = true

	if d == dmax {
		return
	}

	for _, i := range ins {
		switch {
		case strings.Contains(i, "[bksp]"):
			v1 := backspace(v)
			solve(nums, ins, v1, d+1, dmax)
		case strings.Contains(i, "[oct]"):
			v2 := octal(v)
			solve(nums, ins, v2, d+1, dmax)
		case strings.Contains(i, "[/2]"):
			v3 := div(v)
			solve(nums, ins, v3, d+1, dmax)
		case strings.Contains(i, "->"):
			i = strings.Trim(i, "[]")
			pts := strings.Split(i, "->")
			v4 := replace(v, must(strconv.Atoi(pts[0])), must(strconv.Atoi(pts[1])))
			solve(nums, ins, v4, d+1, dmax)
		case strings.Contains(i, "*"):
			v5 := multiply(v, must(strconv.Atoi(strings.Trim(i, "[]*"))))
			solve(nums, ins, v5, d+1, dmax)
		default:
			v6 := add(v, must(strconv.Atoi(strings.Trim(i, "[]"))))
			solve(nums, ins, v6, d+1, dmax)
		}
	}
}

func partOne() {
	f := must(os.ReadFile("input.txt"))
	ins := strings.Split(string(f), " ")

	nums := map[int]bool{}
	solve(nums, ins, 0, 0, 3)

	s := 0
	for val := range nums {
		s += val
	}

	fmt.Println(s)
}
