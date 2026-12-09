package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
)

const (
	inputFileName = "input.txt"
	// inputFileName = "sample1.txt"
	// inputFileName = "sample2.txt"
	// inputFileName = "sample3.txt"
	// inputFileName = "sample4.txt"
	// inputFileName = "sample5.txt"
	// inputFileName = "sample6.txt"
)

var lookup map[string]int
var reverseLookup map[int]string

func main() {
	chars, err := readInputFile()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	lookup = make(map[string]int)
	lookup["r"] = 0
	lookup["o"] = 1
	lookup["y"] = 2
	lookup["g"] = 3
	lookup["b"] = 4
	lookup["v"] = 5
	reverseLookup = make(map[int]string)
	reverseLookup[0] = "r"
	reverseLookup[1] = "o"
	reverseLookup[2] = "y"
	reverseLookup[3] = "g"
	reverseLookup[4] = "b"
	reverseLookup[5] = "v"

	distance := programDistance(chars)
	fmt.Printf("Part 1: %d\n", distance)

	counts := make(map[string]int)
	for _, char := range chars {
		currCount := counts[char]
		currCount++
		counts[char] = currCount
	}

	newProgram := maxDistanceProgram(chars, counts)
	distance = programDistance(newProgram)
	fmt.Printf("Part 2: %d\n", distance)
}

func programDistance(chars []string) int {
	total := 0
	last := "r"
	for _, char := range chars {
		x := lookup[last]
		y := lookup[char]
		switch {
		case x == y:
			total += 6
		case x < y:
			total += y - x
		case x > y:
			total += 6 - (x - y)
		}
		last = char
	}
	return total
}

func maxDistanceProgram(program []string, counts map[string]int) []string {
	newProgram := []string{}
	currWaypoint := "r"
	for range len(program) {
		candidate := currWaypoint
		for counts[candidate] <= 0 {
			candidateValue := lookup[candidate]
			candidateValue--
			if candidateValue <= 0 {
				candidateValue = len(lookup) - 1
			}
			candidate = reverseLookup[candidateValue]
		}
		count := counts[candidate]
		counts[candidate] = count - 1
		newProgram = append(newProgram, candidate)
	}
	return newProgram
}

func readInputFile() ([]string, error) {
	file, err := os.Open(inputFileName)
	if err != nil {
		return nil, errors.New("Failed to open input file")
	}
	defer file.Close()

	chars := []string{}
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanBytes)
	for scanner.Scan() && scanner.Err() == nil {
		if scanner.Text() == "\n" {
			continue
		}
		chars = append(chars, scanner.Text())
	}

	return chars, nil
}
