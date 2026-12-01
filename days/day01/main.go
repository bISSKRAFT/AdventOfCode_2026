// Advent of Code 2026, day 1.
package main

import (
	"cmp"
	"fmt"
	"log"
	"slices"
	"strconv"

	parser "aoc2026/internal/input"
)

func main() {
	input, err := parser.Read("../../inputs/day01.txt", "\n", strconv.Atoi)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Part 1:", part1(input))
	// fmt.Println("Part 2:", part2(raw))
}

type entry struct {
	key, count int
}

func part1(input []int) int {
	m := make(map[int]int)
	for _, value := range input {
		m[value]++
	}
	e := make([]entry, 0, len(m))
	for key, value := range m {
		e = append(e, entry{key, value})
	}
	slices.SortFunc(e, func(a, b entry) int {
		if a.count == b.count {
			cmp.Compare(a.key, b.key)
		}
		return cmp.Compare(b.count, a.count)
	})
	n := min(3, len(e))
	keys := make([]int, n)
	for i := range n {
		keys[i] = e[i].key
	}
	product := 1
	for _, value := range keys {
		product *= value
	}
	return product
}
