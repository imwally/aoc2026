package main

import (
	"fmt"

	aocutil "github.com/imwally/aoc2026"
)

func main() {
	lines := aocutil.GetLinesFromFile("input.txt")

	wayPoints := "roygbv"

	// Way point position
	wpp := 1

	total := 0
	current := 0

	for _, pos := range lines[0] {
		for ; ; wpp++ {
			current++

			if wpp >= len(wayPoints) {
				wpp = 0
			}

			if byte(pos) == wayPoints[wpp] {
				total += current
				current = 0
				wpp++
				break
			}
		}
	}

	fmt.Println(total)
}
