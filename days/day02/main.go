package main

import (
	"fmt"
	"os"
	"strings"
)

func computeTotalDistance(input string) int {
	x, y := 0, 0
	total := 0
	pattern := map[string]int{
		"r": 0,
		"o": 1,
		"y": 2,
		"g": 3,
		"b": 4,
		"v": 5,
	}

	for _, char := range input {
		y = pattern[string(char)]

		if x < y {
			total += y - x
		} else {
			total += 6 - (x - y)
		}

		x = y
	}

	return total
}

func solvePartOne(input string) int {
	return computeTotalDistance(input)
}

func makeLongestDistancePattern(input string) string {
	counts := make(map[rune]int)
	for _, char := range input {
		counts[char]++
	}

	order := []rune{'r', 'v', 'b', 'g', 'y', 'o'}
	longestPattern := ""

	for _, char := range order {
		for counts[char] > 0 {
			longestPattern += string(char)
			counts[char]--
		}
	}

	return longestPattern
}

func solvePartTwo(input string) int {
	longestPattern := makeLongestDistancePattern(input)
	return computeTotalDistance(longestPattern)
}

func readInput() string {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	return strings.TrimSpace(string(data))
}

func main() {
	input := readInput()
	fmt.Println("Part 1:", solvePartOne(input))
	fmt.Println("Part 2:", solvePartTwo(input))
}
