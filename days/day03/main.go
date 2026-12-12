package main

import (
	"fmt"
	"log"

	parser "aoc2026/internal/input"
)

func main() {
	input, err := parser.Read("inputs/day03.txt", "\n", parser.Identity)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Part 1:", part1(input))
	// fmt.Println("Part 2:", part2(input))
}

func part1(input []string) int {
	// declare constants
	counter := 0
	W := len(input[0]) // 141x141 grid
	H := len(input)
	active := make([]int, W) // accending sorted buffer

	for row_i, row := range input {
		// prefix buffer
		// active = active[:0] // TODO: make safe
		head := 0
		tail := 0
		for right := 0; right < W; right++ {
			if row[right] != '#' {
				continue
			}
			// Pruning - retire stale lefts
			for tail-head > 0 && right-active[head] > H-1-row_i {
				// active = active[1:]
				head++
			}
			for _, l := range active[head:tail] {
				if isSquare(input, pair{l, right}, row_i) {
					counter++
				}
			}
			active[tail] = right
			tail++
		}

	}
	return counter
}

type pair struct{ left, right int }

func isSquare(input []string, p pair, crtRow int) bool {
	s := p.right - p.left
	if s <= 0 || crtRow+s >= len(input) {
		return false
	}

	bottom := input[crtRow+s]
	return bottom[p.left] == '#' && bottom[p.right] == '#'
}

func part2(input []string) int {
	return 0
}
