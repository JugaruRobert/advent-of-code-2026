package main

import (
	"fmt"
	"os"
	"strings"
)

func solvePartOne(input string) string {
	return "Not implemented"
}

func solvePartTwo(input string) string {
	return "Not implemented"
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
