package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
)

func main() {
	ids := make(map[string]int)

	f, err := os.Open("input.txt")
	if err != nil {
		log.Println(err)
	}

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		ids[scanner.Text()]++
	}

	type kv struct {
		Key   string
		Value int
	}

	var ss []kv
	for k, v := range ids {
		ss = append(ss, kv{k, v})
	}

	sort.Slice(ss, func(i, j int) bool {
		return ss[i].Value < ss[j].Value
	})

	total := 1
	for _, x := range ss[:3] {
		num, _ := strconv.Atoi(x.Key)
		total = total * num
	}

	fmt.Println(total)
}
