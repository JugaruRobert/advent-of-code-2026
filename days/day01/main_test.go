package main

import (
	"os"
	"strings"
	"testing"
)

func readExample() string {
	data, err := os.ReadFile("example.txt")
	if err != nil {
		panic(err)
	}

	return strings.TrimSpace(string(data))
}

func TestSolvePartOne(t *testing.T) {
	input := readExample()
	got := solvePartOne(input)
	want := "Not implemented" // Replace with expected answer

	if got != want {
		t.Errorf("Part 1: got %s, want %s", got, want)
	}
}

func TestSolvePartTwo(t *testing.T) {
	input := readExample()
	got := solvePartTwo(input)
	want := "Not implemented" // Replace with expected answer

	if got != want {
		t.Errorf("Part 2: got %s, want %s", got, want)
	}
}
