// NOTE: I know this is ugly, but I didn't feel like implementing a heap for
// tracking the counts and easily pulling the top 3, so this is what you get

package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
)

const (
	inputFileName = "input.txt"
	// inputFileName = "sample.txt"
)

type quantity struct {
	id    string
	count int
}

func main() {
	lines, err := readInputFile()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	countMap := make(map[string]int)
	for _, line := range lines {
		currCount, ok := countMap[line]
		if !ok {
			countMap[line] = 1
		} else {
			countMap[line] = currCount + 1
		}
	}

	counts := []quantity{}
	for id, count := range countMap {
		newQuantity := quantity{
			id:    id,
			count: count,
		}
		counts = append(counts, newQuantity)
	}

	sort.Slice(counts, func(i, j int) bool {
		return counts[i].count > counts[j].count
	})

	var mostProduct int64 = 1
	for i := range 3 {
		result, _ := strconv.ParseInt(counts[i].id, 10, 64)
		mostProduct *= result
	}
	fmt.Printf("Product of most used IDs: %d\n", mostProduct)

	var leastProduct int64 = 1
	for i := len(counts) - 1; i > len(counts)-4; i-- {
		result, _ := strconv.ParseInt(counts[i].id, 10, 64)
		leastProduct *= result
	}
	fmt.Printf("Product of least used IDs: %d\n", leastProduct)
}

func readInputFile() ([]string, error) {
	file, err := os.Open(inputFileName)
	if err != nil {
		return nil, errors.New("Failed to open input file")
	}
	defer file.Close()

	lines := []string{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() && scanner.Err() == nil {
		lines = append(lines, scanner.Text())
	}

	return lines, nil
}
