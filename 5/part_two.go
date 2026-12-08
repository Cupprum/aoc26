package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func solve2(nums map[int]bool, ins []string, v, d, dmax int) {
	if _, ok := nums[v]; ok {
		return
	}

	nums[v] = true

	if d == dmax {
		return
	}

	for _, i := range ins {
		switch {
		case strings.Contains(i, "[bksp]"):
			v1 := backspace(v)
			if len(strconv.Itoa(v1)) > 4 {
				continue
			}
			solve2(nums, ins, v1, d+1, dmax)
		case strings.Contains(i, "[oct]"):
			v2 := octal(v)
			if len(strconv.Itoa(v2)) > 4 {
				continue
			}
			solve2(nums, ins, v2, d+1, dmax)
		case strings.Contains(i, "[/2]"):
			v3 := div(v)
			if len(strconv.Itoa(v3)) > 4 {
				continue
			}
			solve2(nums, ins, v3, d+1, dmax)
		case strings.Contains(i, "->"):
			i = strings.Trim(i, "[]")
			pts := strings.Split(i, "->")
			v4 := replace(v, must(strconv.Atoi(pts[0])), must(strconv.Atoi(pts[1])))
			if len(strconv.Itoa(v4)) > 4 {
				continue
			}
			solve2(nums, ins, v4, d+1, dmax)
		case strings.Contains(i, "*"):
			v5 := multiply(v, must(strconv.Atoi(strings.Trim(i, "[]*"))))
			if len(strconv.Itoa(v5)) > 4 {
				continue
			}
			solve2(nums, ins, v5, d+1, dmax)
		default:
			v6 := add(v, must(strconv.Atoi(strings.Trim(i, "[]"))))
			if len(strconv.Itoa(v6)) > 4 {
				continue
			}
			solve2(nums, ins, v6, d+1, dmax)
		}
	}
}

func partTwo() {
	f := must(os.ReadFile("input.txt"))
	ins := strings.Split(string(f), " ")

	nums := map[int]bool{}
	solve2(nums, ins, 0, 0, 10000)

	s := 0
	for val := range nums {
		s += val
	}

	fmt.Println(s)
}
