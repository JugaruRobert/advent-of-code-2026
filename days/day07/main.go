package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func getIdCoordinates(instructions []Instruction, id string) string {
	solvedIds := make(map[string]Point, 0)
	progress := true

	for len(instructions) > 0 && progress {
		progress = false

		for i := 0; i < len(instructions); {
			instr := instructions[i]
			resolved := false

			if instr.Action == IsAt {
				x, _ := strconv.Atoi(instr.Params[0])
				y, _ := strconv.Atoi(instr.Params[1])
				solvedIds[instr.Id] = Point{x, y}
				resolved = true
			}

			if instr.Action == IsFrom {
				fromId := instr.Params[0]

				if fromCoord, exists := solvedIds[fromId]; exists {
					x, _ := strconv.Atoi(instr.Params[1])
					y, _ := strconv.Atoi(instr.Params[2])
					solvedIds[instr.Id] = Point{x: x + fromCoord.x, y: y + fromCoord.y}
					resolved = true
				}
			}

			if instr.Action == IsInBetween {
				fromOne := instr.Params[0]
				fromTwo := instr.Params[1]

				fromOneCoord, fromOneExists := solvedIds[fromOne]
				fromTwoCoord, fromTwoExists := solvedIds[fromTwo]

				if fromOneExists && fromTwoExists {
					x := math.Floor(float64((fromOneCoord.x + fromTwoCoord.x) / 2))
					y := math.Floor(float64((fromOneCoord.y + fromTwoCoord.y) / 2))
					solvedIds[instr.Id] = Point{int(x), int(y)}
					resolved = true
				}
			}

			if resolved {
				instructions = append(instructions[:i], instructions[i+1:]...)
				progress = true
			} else {
				i++
			}
		}
	}

	coords := solvedIds[id]
	return strconv.Itoa(coords.x) + "," + strconv.Itoa(coords.y)
}

func solvePartOne(instructions []Instruction) string {
	return getIdCoordinates(instructions, "SHOVEL")
}

func solvePartTwo(instructions []Instruction) string {
	return getIdCoordinates(instructions, "X")
}

func readInput() string {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	return strings.TrimSpace(string(data))
}

func parseInput(input string) []Instruction {
	instructions := make([]Instruction, 0)
	lines := strings.Split(input, "\n")

	for _, line := range lines {
		instr := strings.TrimSpace(string(line))
		parts := strings.Split(instr, " ")

		switch {
		case strings.Contains(instr, "between"):
			instructions = append(instructions, Instruction{Id: parts[0], Action: IsInBetween, Params: []string{parts[len(parts)-3], parts[len(parts)-1]}})
		case strings.Contains(instr, "from"):
			coord := strings.Split(parts[2], ",")
			instructions = append(instructions, Instruction{Id: parts[0], Action: IsFrom, Params: []string{parts[len(parts)-1], coord[0], coord[1]}})
		default:
			coord := strings.Split(parts[3], ",")
			instructions = append(instructions, Instruction{Id: parts[0], Action: IsAt, Params: []string{coord[0], coord[1]}})
		}

	}

	return instructions
}

func main() {
	input := readInput()
	instructions := parseInput(input)
	fmt.Println("Part 1:", solvePartOne(instructions))
	fmt.Println("Part 2:", solvePartTwo(instructions))
}

type ActionType int

const (
	IsInBetween ActionType = iota
	IsAt
	IsFrom
)

type Point struct {
	x int
	y int
}

type Instruction struct {
	Id     string
	Action ActionType
	Params []string
}
