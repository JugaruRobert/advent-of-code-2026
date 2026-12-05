package main

import (
	"fmt"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func applyOperation(current int, op Operation) int {
	switch op.Action {
	case Append:
		return current*10 + op.Params[0]
	case Multiply:
		return current * op.Params[0]
	case Divide:
		return int(math.Floor(float64(current) / float64(op.Params[0])))
	case Replace:
		a := op.Params[0]
		b := op.Params[1]
		currentStr := strconv.Itoa(current)
		currentStr = strings.ReplaceAll(currentStr, strconv.Itoa(a), strconv.Itoa(b))
		newCurrent, _ := strconv.Atoi(currentStr)
		return newCurrent
	case Oct:
		result, _ := strconv.Atoi(strconv.FormatInt(int64(current), 8))
		return result
	case Backspace:
		currentStr := strconv.Itoa(current)
		if len(currentStr) == 1 {
			return 0
		}
		result, _ := strconv.Atoi(currentStr[:len(currentStr)-1])
		return result
	}

	return 0
}

func getUniqueNumbers(current int, uniqueNumbers map[int]struct{}, operations []Operation, applied, maxApplied, maxLength int) map[int]struct{} {
	if maxApplied > 0 && applied >= maxApplied {
		return uniqueNumbers
	}

	for _, op := range operations {
		result := applyOperation(current, op)

		if _, exists := uniqueNumbers[result]; exists {
			continue
		}

		if maxLength > 0 && len(strconv.Itoa(result)) > maxLength {
			continue
		}

		uniqueNumbers[result] = struct{}{}
		uniqueNumbers = getUniqueNumbers(result, uniqueNumbers, operations, applied+1, maxApplied, maxLength)
	}

	return uniqueNumbers
}

func solvePartOne(operations []Operation) int {
	uniqueNumbers := make(map[int]struct{})
	uniqueNumbers[0] = struct{}{}

	uniqueNumbers = getUniqueNumbers(0, uniqueNumbers, operations, 0, 3, 0)

	total := 0
	for num := range uniqueNumbers {
		total += num
	}
	return total
}

func solvePartTwo(operations []Operation) int {
	uniqueNumbers := make(map[int]struct{})
	uniqueNumbers[0] = struct{}{}

	uniqueNumbers = getUniqueNumbers(0, uniqueNumbers, operations, 0, 0, 4)

	total := 0
	for num := range uniqueNumbers {
		total += num
	}
	return total
}

func readInput() string {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	return strings.TrimSpace(string(data))
}

func parseInput(input string) []Operation {
	operations := make([]Operation, 0)
	stringOps := strings.Split(input, " ")

	regex := regexp.MustCompile(`^\[(\d+|\*(\d+)|/(\d+)|(\d+)->(\d+)|(oct)|(bksp))\]$`)

	for _, op := range stringOps {
		matches := regex.FindStringSubmatch(op)

		switch {
		case matches[6] != "":
			operations = append(operations, Operation{Action: Oct})

		case matches[7] != "":
			operations = append(operations, Operation{Action: Backspace})

		case matches[2] != "":
			n, _ := strconv.Atoi(matches[2])
			operations = append(operations, Operation{Action: Multiply, Params: []int{n}})

		case matches[3] != "":
			n, _ := strconv.Atoi(matches[3])
			operations = append(operations, Operation{Action: Divide, Params: []int{n}})

		case matches[4] != "":
			a, _ := strconv.Atoi(matches[4])
			b, _ := strconv.Atoi(matches[5])
			operations = append(operations, Operation{Action: Replace, Params: []int{a, b}})

		case matches[1] != "":
			n, _ := strconv.Atoi(matches[1])
			operations = append(operations, Operation{Action: Append, Params: []int{n}})
		}

	}

	return operations
}

func main() {
	input := readInput()
	operations := parseInput(input)
	fmt.Println("Part 1:", solvePartOne(operations))
	fmt.Println("Part 2:", solvePartTwo(operations))
}

type ActionType int

const (
	Append ActionType = iota
	Multiply
	Divide
	Replace
	Oct
	Backspace
)

type Operation struct {
	Action ActionType
	Params []int
}
