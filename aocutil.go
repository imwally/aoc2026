package aocutil

import (
	"bufio"
	"log"
	"os"
)

func GetLinesFromFile(filename string) []string {
	f, err := os.Open(filename)
	if err != nil {
		log.Println(err)
	}

	var lines []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	return lines
}
