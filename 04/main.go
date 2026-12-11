package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
)

const (
	inputFileName = "input.txt"
	// inputFileName = "sample.txt"
)

func main() {
	input, err := readInputFile()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	count := 0
	for _, barcode := range input {
		count += minimumInstructions(barcode)
	}
	fmt.Println(count)
}

func minimumInstructions(barcode string) int {
	for i := 1; i < len(barcode); i++ {
		match := true
		for j := range i {
			baseChar := barcode[j]
			for k := j; k < len(barcode); k += i {
				if baseChar == '?' {
					baseChar = barcode[k]
				} else if barcode[k] != '?' && barcode[k] != baseChar {
					match = false
					break
				}
			}
		}
		if match {
			return i
		}
	}
	return len(barcode)
}

func readInputFile() ([]string, error) {
	file, err := os.Open(inputFileName)
	if err != nil {
		return nil, errors.New("Failed to open input file")
	}
	defer file.Close()

	lines := []string{}
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)
	for scanner.Scan() {
		line := scanner.Text()
		lines = append(lines, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return lines, nil
}
