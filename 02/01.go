package main

import (
	"fmt"

	aocutil "github.com/imwally/aoc2026"
)

func main() {
	lines := aocutil.GetLinesFromFile("input.txt")
	line := lines[0]

	waypoints := "roygbv"

	total := 0
	current := 0
	j := 1

	for i := 0; i < len(line); i++ {
		for {
			current++
			if j >= len(waypoints) {
				j = 0
			}

			if byte(line[i]) == waypoints[j] {
				total += current
				current = 0
				j++
				break
			}

			j++
		}
	}

	fmt.Println(total)
}
