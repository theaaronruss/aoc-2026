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
)

func main() {
	chars, err := readInputFile()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	total := 0
	for i := 1; i < len(chars)-1; i++ {
		x := charValue(chars[i-1])
		y := charValue(chars[i])
		var distance int
		switch {
		case x == y:
			distance = 6
		case x < y:
			distance = y - x
		case x > y:
			distance = 6 - (x - y)
		}
		total += distance
	}

	fmt.Println(total)
}

func charValue(input string) int {
	switch input {
	case "r":
		return 0
	case "o":
		return 1
	case "y":
		return 2
	case "g":
		return 3
	case "b":
		return 4
	case "v":
		return 5
	default:
		return 0
	}
}

func readInputFile() ([]string, error) {
	file, err := os.Open(inputFileName)
	if err != nil {
		return nil, errors.New("Failed to open input file")
	}
	defer file.Close()

	chars := []string{"r"}
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanBytes)
	for scanner.Scan() && scanner.Err() == nil {
		chars = append(chars, scanner.Text())
	}

	return chars, nil
}
