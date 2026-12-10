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
	// inputFileName = "sample7.txt"
	// inputFileName = "sample8.txt"
)

func main() {
	input, err := readInputFile()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	count := 0
	for y := range len(input) {
		// for y := 0; y < len(input); y++ {
		for x := 0; x < len(input[y]); x++ {
			if input[y][x] != '#' {
				continue
			}
			newCount := scanSubSquare(input, x, y)
			// fmt.Printf("Found tree at (%d, %d), %d squares\n", x, y, newCount)
			// TODO: REMOVE!
			// os.Exit(1)
			count += newCount
		}
	}

	fmt.Println(count)
}

func scanSubSquare(input [][]byte, originX int, originY int) int {
	count := 0
	for y := originY; y < len(input); y++ {
		for x := originX + 1; x < len(input[y]); x++ {
			if input[y][x] != '#' {
				continue
			}
			deltaX := x - originX
			deltaY := y - originY
			fromOriginX := originX - deltaY
			fromOriginY := originY + deltaX
			fromFoundX := x - deltaY
			fromFoundY := y + deltaX
			if fromOriginX < 0 || fromOriginX >= len(input[y]) || fromOriginY < 0 || fromOriginY >= len(input) {
				continue
			}
			if fromFoundX < 0 || fromFoundX >= len(input[y]) || fromFoundY < 0 || fromFoundY >= len(input) {
				continue
			}
			if input[fromOriginY][fromOriginX] == '#' && input[fromFoundY][fromFoundX] == '#' {
				count++
			}
		}
	}
	return count
}

func readInputFile() ([][]byte, error) {
	file, err := os.Open(inputFileName)
	if err != nil {
		return nil, errors.New("Failed to open input file")
	}
	defer file.Close()

	output := [][]byte{}
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)
	for scanner.Scan() {
		line := scanner.Text()
		row := readInputLine(line)
		output = append(output, row)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return output, nil
}

func readInputLine(line string) []byte {
	columns := make([]byte, len(line))
	for i := range len(line) {
		columns[i] = line[i]
	}
	return columns
}
