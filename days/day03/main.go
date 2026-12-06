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
	// H := len(input)
	counter := 0
	W := len(input[0])
	hits := make([]int, 0, W)
	for row_i, row := range input {
		hits = hits[:0]
		for j, col := range row {
			if col == '#' {
				hits = append(hits, j)
			}
		}
		if len(hits) == 0 {
			continue
		}
		// invoke finding algorithm here
		pairs := findPairs(row, hits)
		if pairs == nil {
			continue
		}
		for _, pair := range pairs {
			if isSquare(input, pair, row_i) {
				counter++
			}
		}

	}
	return counter
}

type pair struct{ left, right int }

func findPairs(row string, hits []int) []pair {
	// TODO: rewalks the row with hits - optimize
	var pairs []pair
	if len(row) == 0 {
		return pairs
	}

	for _, hit := range hits {
		for j := hit + 1; j < len(row); j++ {
			if row[j] != '#' {
				continue
			}
			pairs = append(pairs, pair{hit, j})
		}
	}
	return pairs
}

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
