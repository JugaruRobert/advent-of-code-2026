package main

import (
	"fmt"
	"os"
	"strings"
)

func isOutOfBounds(input []string, x, y int) bool {
	return x < 0 || x >= len(input) || y < 0 || y > len(input[0])
}

func isSquare(input []string, i, j, x, y int) bool {
	if input[i][j] != '#' || input[x][y] != '#' {
		return false
	}

	rowSide := y - j
	colSide := x - i

	rightCornerX := x + rowSide
	rightCornerY := y - colSide

	leftCornerX := i + rowSide
	leftCornerY := j - colSide

	if isOutOfBounds(input, rightCornerX, rightCornerY) || isOutOfBounds(input, leftCornerX, leftCornerY) {
		return false
	}

	return input[rightCornerX][rightCornerY] == '#' && input[leftCornerX][leftCornerY] == '#'
}

func solvePartOne(input []string) int {
	squares := 0

	for i := 0; i < len(input); i++ {
		for j := 0; j < len(input[i]); j++ {
			val := input[i][j]

			if val != '#' {
				continue
			}

			for k := j + 1; k < len(input[i]); k++ {
				if isSquare(input, i, j, i, k) {
					squares++
				}
			}
		}
	}

	return squares
}

func solvePartTwo(input []string) int {
	squares := 0

	for i := 0; i < len(input); i++ {
		for j := 0; j < len(input[i]); j++ {
			val := input[i][j]

			if val != '#' {
				continue
			}

			for x := i; x < len(input); x++ {
				for y := j + 1; y < len(input[x]); y++ {
					if isSquare(input, i, j, x, y) {
						squares++
					}
				}
			}
		}
	}

	return squares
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
