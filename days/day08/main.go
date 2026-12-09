package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func solvePartOne(seed string, start int, end int) string {
	pass := seed
	n := 1

	for len(pass) < (start + end) {
		for i := 2*n - 2; i >= n-1; i-- {
			pass = pass + string(pass[i])
		}

		n++
	}

	return pass[(start - 1) : (start-1)+end]
}

func solvePartTwo(seed string, start int, end int) string {
	return ""
}

func readInput() string {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	return strings.TrimSpace(string(data))
}

func parseInput(input string) (string, int, int) {
	lines := strings.Split(input, "\n")
	seed := strings.TrimSpace(strings.Split(lines[0], ": ")[1])
	start, _ := strconv.Atoi(strings.TrimSpace(strings.Split(lines[1], ": ")[1]))
	length, _ := strconv.Atoi(strings.TrimSpace(strings.Split(lines[2], ": ")[1]))
	return seed, start, length
}

func main() {
	input := readInput()
	seed, start, length := parseInput(input)
	fmt.Println("Part 1:", solvePartOne(seed, start, length))
	fmt.Println("Part 2:", solvePartTwo(seed, start, length))
}
