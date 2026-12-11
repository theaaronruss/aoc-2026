package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	buttons := strings.Split(input, " ")
	results := make(map[int]struct{})
	pressButton(0, results, buttons, "")
	sum := 0
	for key := range results {
		sum += key
	}
	fmt.Println(sum)
}

func pressButton(currValue int, results map[int]struct{}, buttons []string, button string) {
	if button == "" {
		results[0] = struct{}{}
	} else {
		newValue := callButton(currValue, button)
		if _, ok := results[newValue]; ok {
			return
		}
		if newValue > 9999 {
			return
		}
		currValue = newValue
		results[currValue] = struct{}{}
	}
	for _, b := range buttons {
		pressButton(currValue, results, buttons, b)
	}
}

func callButton(currValue int, button string) int {
	switch {
	case strings.Contains(button, "*"):
		numberStr := button[2 : len(button)-1]
		number, _ := strconv.Atoi(numberStr)
		return multiply(currValue, number)
	case strings.Contains(button, "/"):
		numberStr := button[2 : len(button)-1]
		number, _ := strconv.Atoi(numberStr)
		return divide(currValue, number)
	case strings.Contains(button, "->"):
		parts := strings.Split(button, "->")
		find := parts[0][1:]
		repl := parts[1][0 : len(parts[1])-1]
		return replace(currValue, find, repl)
	case strings.Contains(button, "oct"):
		return octal(currValue)
	case strings.Contains(button, "bksp"):
		return backspace(currValue)
	default:
		numberStr := button[1 : len(button)-1]
		number, _ := strconv.Atoi(numberStr)
		return num(currValue, number)
	}
}

func num(currValue int, buttonNumber int) int {
	temp := buttonNumber
	for temp > 0 {
		temp /= 10
		currValue *= 10
	}
	return currValue + buttonNumber
}

func multiply(currValue int, buttonNumber int) int {
	return currValue * buttonNumber
}

func divide(currValue int, buttonNumber int) int {
	return currValue / buttonNumber
}

func replace(currValue int, find string, replace string) int {
	currValueStr := strconv.Itoa(currValue)
	currValueStr = strings.ReplaceAll(currValueStr, find, replace)
	currValue, _ = strconv.Atoi(currValueStr)
	return currValue
}

func octal(currValue int) int {
	place := 1
	result := 0
	for currValue > 0 {
		remainder := currValue % 8
		currValue /= 8
		result = result + (place * remainder)
		place *= 10
	}
	return result
}

func backspace(currValue int) int {
	return currValue / 10
}

const (
	input = "[oct] [*5] [bksp] [1->9] [6] [*7] [0->7] [/3] [1]" // input
	// input = "[9] [*9] [/2] [1->9] [oct] [bksp]" // sample
)
