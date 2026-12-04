package main

import (
	"fmt"

	aocutil "github.com/imwally/aoc2026"
)

func calculateDistance(program string) int {
	wayPoints := "roygbv"

	// Way point position
	wpp := 1

	total := 0
	current := 0

	for _, pos := range program {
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

	return total
}

func main() {
	lines := aocutil.GetLinesFromFile("input.txt")

	fmt.Println("Part 1:", calculateDistance(lines[0]))

	numColors := make(map[rune]int)

	for _, c := range lines[0] {
		numColors[c]++
	}

	longDistanceProgram := make([]rune, len(lines[0]))

	i := 0
	for j := 0; j < len(numColors); j++ {
		for numColors['r'] > 0 {
			longDistanceProgram[i] = 'r'
			i++
			numColors['r']--
		}

		for numColors['v'] > 0 {
			longDistanceProgram[i] = 'v'
			i++
			numColors['v']--
		}

		for numColors['b'] > 0 {
			longDistanceProgram[i] = 'b'
			i++
			numColors['b']--
		}

		for numColors['g'] > 0 {
			longDistanceProgram[i] = 'g'
			i++
			numColors['g']--
		}

		for numColors['y'] > 0 {
			longDistanceProgram[i] = 'y'
			i++
			numColors['y']--
		}

		for numColors['o'] > 0 {
			longDistanceProgram[i] = 'o'
			i++
			numColors['o']--
		}
	}

	fmt.Println("Part 2:", calculateDistance(string(longDistanceProgram)))
}
