package main

import (
	"fmt"
	"math/big"
	"os"
	"strconv"
	"strings"
)

type rule struct {
	lhs  string
	kind string // "at" | "from" | "between"
	a, b string
	ref  string
}

func parseLine(line string) rule {
	parts := strings.SplitN(line, " is ", 2)
	r := rule{lhs: parts[0]}
	rest := parts[1]
	switch {
	case strings.HasPrefix(rest, "at "):
		r.kind = "at"
		c := strings.Split(rest[3:], ",")
		r.a, r.b = c[0], c[1]
	case strings.HasPrefix(rest, "between "):
		r.kind = "between"
		ab := strings.Split(rest[8:], " and ")
		r.a, r.b = ab[0], ab[1]
	default:
		r.kind = "from"
		i := strings.Index(rest, " from ")
		c := strings.Split(rest[:i], ",")
		r.a, r.b = c[0], c[1]
		r.ref = rest[i+6:]
	}
	return r
}

// rref reduces m to reduced row echelon form; pivot[col] is the pivot row, or -1 if free.
func rref(m [][]*big.Rat, nCols int) []int {
	n := len(m)
	pivot := make([]int, nCols)
	for i := range pivot {
		pivot[i] = -1
	}
	row := 0
	for col := 0; col < nCols; col++ {
		p := -1
		for r := row; r < n; r++ {
			if m[r][col].Sign() != 0 {
				p = r
				break
			}
		}
		if p == -1 {
			continue
		}
		if p != row {
			m[row], m[p] = m[p], m[row]
		}
		inv := new(big.Rat).Inv(m[row][col])
		for j := col; j < len(m[row]); j++ {
			m[row][j].Mul(m[row][j], inv)
		}
		for r := 0; r < n; r++ {
			if r == row {
				continue
			}
			f := new(big.Rat).Set(m[r][col])
			if f.Sign() == 0 {
				continue
			}
			for j := col; j < len(m[row]); j++ {
				tmp := new(big.Rat).Mul(f, m[row][j])
				m[r][j].Sub(m[r][j], tmp)
			}
		}
		pivot[col] = row
		row++
	}
	return pivot
}

func ratStr(r *big.Rat) string {
	if r.Denom().Cmp(big.NewInt(1)) == 0 {
		return r.Num().String()
	}
	return r.String()
}

func solve(target string) (string, string) {
	data := must(os.ReadFile("input.txt"))
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")

	rules := make([]rule, 0, len(lines))
	adj := map[string][]string{}
	addEdge := func(u, v string) {
		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}
	for _, line := range lines {
		r := parseLine(line)
		rules = append(rules, r)
		switch r.kind {
		case "from":
			addEdge(r.lhs, r.ref)
		case "between":
			addEdge(r.lhs, r.a)
			addEdge(r.lhs, r.b)
		}
	}

	comp := map[string]bool{target: true}
	stack := []string{target}
	for len(stack) > 0 {
		u := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, v := range adj[u] {
			if !comp[v] {
				comp[v] = true
				stack = append(stack, v)
			}
		}
	}

	loc := map[string]int{}
	k := 0
	for n := range comp {
		loc[n] = k
		k++
	}

	var rows [][]*big.Rat
	for _, r := range rules {
		if !comp[r.lhs] {
			continue
		}
		row := make([]*big.Rat, k+2)
		for j := range row {
			row[j] = new(big.Rat)
		}
		switch r.kind {
		case "at":
			row[loc[r.lhs]].SetInt64(1)
			row[k].SetInt64(int64(must(strconv.Atoi(r.a))))
			row[k+1].SetInt64(int64(must(strconv.Atoi(r.b))))
		case "from":
			row[loc[r.lhs]].SetInt64(1)
			row[loc[r.ref]].SetInt64(-1)
			row[k].SetInt64(int64(must(strconv.Atoi(r.a))))
			row[k+1].SetInt64(int64(must(strconv.Atoi(r.b))))
		case "between":
			row[loc[r.lhs]].SetInt64(2)
			row[loc[r.a]].SetInt64(-1)
			row[loc[r.b]].SetInt64(-1)
		}
		rows = append(rows, row)
	}

	pivot := rref(rows, k)
	ti := loc[target]
	if pivot[ti] == -1 {
		panic("target not determined: " + target)
	}
	pr := pivot[ti]
	return ratStr(rows[pr][k]), ratStr(rows[pr][k+1])
}

func partOne() {
	x, y := solve("SHOVEL")
	fmt.Println(x + "," + y)
}
