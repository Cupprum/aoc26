package main

import "fmt"

func must[T any](a T, err error) T {
	if err != nil {
		panic(err)
	}
	return a
}

func main() {
	fmt.Println("Part 1:")
	partOne()
	// fmt.Println("Part 2:")
	// partTwo()
}
