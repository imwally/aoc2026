package main

import (
	"fmt"
	"sort"
	"strconv"

	aocutil "github.com/imwally/aoc2026"
)

func main() {
	lines := aocutil.GetLinesFromFile("input.txt")

	ids := make(map[string]int)
	for _, line := range lines {
		ids[line]++
	}

	// Create kv struct for which we can create a slice to sort by value.
	type kv struct {
		Key   string
		Value int
	}

	var ss []kv
	for k, v := range ids {
		ss = append(ss, kv{k, v})
	}

	sort.Slice(ss, func(i, j int) bool {
		return ss[i].Value > ss[j].Value
	})

	// Part 1
	dayOneTotal := 1
	for _, x := range ss[:3] {
		num, _ := strconv.Atoi(x.Key)
		dayOneTotal = dayOneTotal * num
	}

	fmt.Println("Day 1:", dayOneTotal)

	// Part 2
	dayTwoTotal := 1
	for _, x := range ss[len(ss)-3:] {
		num, _ := strconv.Atoi(x.Key)
		dayTwoTotal = dayTwoTotal * num
	}

	fmt.Println("Day 2:", dayTwoTotal)
}
