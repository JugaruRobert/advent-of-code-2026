package main

import (
	"fmt"
	"os"
	"strings"
)

func computeBarcodeLength(input string) int {
	period := 0

	valid := false
	for valid == false {
		valid = true
		period++

		pattern := make([]byte, period)
		for i := range pattern {
			pattern[i] = '?'
		}

		for i := 0; i < len(input); i++ {
			repeatPos := i % period
			a := input[i]
			b := pattern[repeatPos]

			if a == '?' || b == '?' || a == b {
				if pattern[repeatPos] == '?' {
					pattern[repeatPos] = a
				}
				continue
			}

			valid = false
			break
		}
	}

	return period
}

func solvePartOne(input []string) int {
	total := 0

	for _, line := range input {
		total += computeBarcodeLength(strings.TrimSpace(line))
	}

	return total
}

func solvePartTwo(input []string) int {
	fullLine := ""
	for _, line := range input {
		fullLine += strings.TrimSpace(line)
	}
	return computeBarcodeLength(fullLine)
}

func readInput() []string {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	input := strings.TrimSpace(string(data))
	return strings.Split(input, "\n")
}

func main() {
	input := readInput()
	fmt.Println("Part 1:", solvePartOne(input))
	fmt.Println("Part 2:", solvePartTwo(input))
}
