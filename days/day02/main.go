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
	fmt.Println("Part 2:", part2(strings.Join(input, "")))
}

const (
	WAYPOINTS = "roygbv"
	OPTIMIZER = "rvbgyo"
)

func distance(target int, prev int) int {
	return (target - prev%6 + 6) % 6
}

func part1(program string) int {
	total := 0
	position := 0
	for _, value := range program {
		distance := distance(strings.IndexRune(WAYPOINTS, value), position)
		if distance == 0 {
			distance = 6
		}
		position += distance
		total += distance
	}
	return total
}

func part2(program string) int {
	counter := make(map[rune]int)
	for _, value := range program {
		counter[value]++
	}
	prev := 0 // r
	total := 0
	for _, color := range OPTIMIZER {
		n := counter[color]
		d := distance(strings.IndexRune(WAYPOINTS, color), prev)
		if d == 0 {
			d = 6
		}
		total += d + 6*(n-1)
		prev = strings.IndexRune(WAYPOINTS, color)
	}
	return total
}
