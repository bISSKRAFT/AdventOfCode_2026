package main

import (
	"fmt"
	"log"
	"strings"

	parser "aoc2026/internal/input"
)

func main() {
	input, err := parser.Read("inputs/day02.txt", "\n", func(s string) (string, error) { return s, nil })
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Part 1:", part1(strings.Join(input, "")))
	// fmt.Println("Part 2:", part2(input))
}

const WAYPOINTS = "roygbv"

func part1(input string) int {
	total := 0
	position := 0
	for _, value := range input {
		waypoint_index := strings.IndexRune(WAYPOINTS, value)
		distance := (waypoint_index - position%6 + 6) % 6
		if distance == 0 {
			distance = 6
		}
		position += distance
		total += distance
	}
	return total
}
