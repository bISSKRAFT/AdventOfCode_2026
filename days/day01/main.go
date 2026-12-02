// Advent of Code 2026, day 1.
package main

import (
	"fmt"
	"log"
	"strconv"

	parser "aoc2026/internal/input"
)

func main() {
	input, err := parser.Read("inputs/day01.txt", "\n", strconv.Atoi)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}

type entry struct {
	key, count int
}

func part1(input []int) int {
	e := sort(input, false)
	return extract(e)
}

func part2(input []int) int {
	e := sort(input, true)
	return extract(e)
}
