package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func getMinDistance(connections map[int][]int, start int, end int) int {
	queue := []int{start}
	visited := make(map[int]bool)
	distance := 0

	for len(queue) > 0 {
		levelSize := len(queue)

		for i := 0; i < levelSize; i++ {
			current := queue[0]
			queue = queue[1:]

			if current == end {
				return distance
			}

			for _, neighbour := range connections[current] {
				if !visited[neighbour] {
					queue = append(queue, neighbour)
					visited[neighbour] = true
				}
			}
		}

		distance++
	}

	return distance
}

func solvePartOne(connections map[int][]int) int {
	sqlen := math.Sqrt(float64(len(connections)))
	dist := sqlen - 1
	middle := 0

	corners := make([]int, 0)

	for key := range connections {
		if len(connections[key]) == 2 {
			corners = append(corners, key)
		}
	}

	for key := range connections {
		if len(connections[key]) <= 3 {
			continue
		}

		valid := true
		for _, corner := range corners {
			if getMinDistance(connections, key, corner) != int(dist) {
				valid = false
				break
			}
		}

		if valid {
			middle = key
			break
		}
	}

	return middle
}

func solvePartTwo(connections map[int][]int) int {
	fmt.Print("Not solved yet")
	return 0
}

func readInput() string {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	return strings.TrimSpace(string(data))
}

func parseInput(input string) map[int][]int {
	lines := strings.Split(input, "\n")
	connections := map[int][]int{}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		parts := strings.Split(line, "-")
		from, _ := strconv.Atoi(parts[0])

		if _, exists := connections[from]; !exists {
			connections[from] = []int{}
		}

		toParts := strings.Split(parts[1], ",")

		for _, toPart := range toParts {
			to, _ := strconv.Atoi(toPart)
			connections[from] = append(connections[from], to)

			if _, exists := connections[to]; !exists {
				connections[to] = []int{}
			}

			connections[to] = append(connections[to], from)
		}
	}

	return connections
}

func main() {
	input := readInput()
	connections := parseInput(input)
	fmt.Println("Part 1:", solvePartOne(connections))
	fmt.Println("Part 2:", solvePartTwo(connections))
}
