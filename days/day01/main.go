package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func getSortedKeysByOccurence(input []int) []int {
	counts := make(map[int]int)

	for _, n := range input {
		counts[n]++
	}

	keys := make([]int, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}

	sort.Slice(keys, func(i, j int) bool {
		return counts[keys[i]] > counts[keys[j]]
	})

	return keys
}

func solvePartOne(input []int) int {
	keys := getSortedKeysByOccurence(input)

	first := keys[0]
	second := keys[1]
	third := keys[2]

	return first * second * third
}

func solvePartTwo(input []int) int {
	keys := getSortedKeysByOccurence(input)

	first := keys[len(keys)-1]
	second := keys[len(keys)-2]
	third := keys[len(keys)-3]

	return first * second * third
}

func readInput() []int {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	input := strings.TrimSpace(string(data))
	lines := strings.Split(input, "\n")
	numbers := make([]int, len(lines))

	for i, line := range lines {
		n, _ := strconv.Atoi(strings.TrimSpace(line))
		numbers[i] = n
	}

	return numbers
}

func main() {
	input := readInput()
	fmt.Println("Part 1:", solvePartOne(input))
	fmt.Println("Part 2:", solvePartTwo(input))
}
