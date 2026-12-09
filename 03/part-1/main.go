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
	// inputFileName = "sample9.txt"
	// inputFileName = "sample10.txt"
)

type Point struct {
	x int
	y int
}

func main() {
	input, err := readInputFile()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	totalSquares := 0
	for y := 0; y < len(input)-1; y++ {
		for x := 0; x < len(input[y])-1; x++ {
			if input[y][x] == '#' {
				totalSquares += countSubSquares(input, Point{
					x: x,
					y: y,
				})
			}
		}
	}

	fmt.Println(totalSquares)
}

func countSubSquares(input [][]byte, tree Point) int {
	count := 0
	for i := 1; i < len(input); i++ {
		x := tree.x + i
		y := tree.y + i
		if x >= len(input) || y >= len(input) || input[y][x] != '#' {
			continue
		}
		if input[tree.y][x] == '#' && input[y][tree.x] == '#' {
			count++
		}
	}

	// for y := tree.y + 1; y < len(input); y++ {
	// 	for x := tree.x + 1; x < len(input[y]); x++ {
	// 		if input[y][x] != '#' {
	// 			continue
	// 		}
	// 		if input[tree.y][x] == '#' && input[y][tree.x] == '#' {
	// 			fmt.Printf("(%d, %d) - (%d, %d) - (%d, %d) - (%d, %d)\n",
	// 				tree.x, tree.y, tree.x, y, x, y, x, tree.y)
	// 			count++
	// 		}
	// 	}
	// }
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
