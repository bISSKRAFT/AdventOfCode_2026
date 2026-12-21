package main

import (
	"fmt"
	"log"

	parser "aoc2026/internal/input"
)

var (
	W int
	H int
)

func main() {
	input, err := parser.Read("inputs/day03.txt", "\n", parser.Identity)
	if err != nil {
		log.Fatal(err)
	}
	W = len(input[0])
	H = len(input)
	// fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}

func part1(input []string) int {
	// declare constants
	counter := 0
	active := make([]int, W) // accending sorted buffer

	for row_i, row := range input {
		// index cursor for safe accessing
		head := 0
		tail := 0
		for right := 0; right < W; right++ {
			if row[right] != '#' {
				continue
			}
			// Pruning - retire stale lefts
			for tail-head > 0 && right-active[head] > H-1-row_i {
				head++
			}
			for _, left := range active[head:tail] {
				if isSquare(input, pair{left, right}, row_i) {
					counter++
				}
			}
			active[tail] = right
			tail++
		}

	}
	return counter
}

func part2(input []string) int {
	candidates := buildCandidateList(input)
	return diagonalAlgo(input, candidates)
}

func buildCandidateList(input []string) []point {
	candidates := make([]point, 0)

	for row, val := range input {
		for col, val := range val {
			if val == '#' {
				candidates = append(candidates, point{row, col})
			}
		}
	}
	return candidates
}

func diagonalAlgo(input []string, cand []point) int {
	// treat two points as diagonal of a square
	// check: the diagonals are 90 deg in a square
	counter := 0
	canLen := len(cand)
	for i := 0; i < canLen; i++ {
		for j := i + 1; j < canLen; j++ {
			// derive the other corners
			rA := (cand[i].row + cand[j].row) - (cand[j].col - cand[i].col)
			if rA%2 != 0 {
				continue
			}
			rA = rA / 2
			cA := (cand[i].col + cand[j].col) + (cand[j].row - cand[i].row)
			if cA%2 != 0 {
				continue
			}
			cA = cA / 2

			if 0 > rA || rA >= H || 0 > cA || cA >= W {
				continue
			}
			rB := (cand[i].row + cand[j].row) + (cand[j].col - cand[i].col)
			if rB%2 != 0 {
				continue
			}
			rB = rB / 2
			cB := (cand[i].col + cand[j].col) - (cand[j].row - cand[i].row)
			if cB%2 != 0 {
				continue
			}
			cB = cB / 2
			if 0 > rB || rB >= H || 0 > cB || cB >= W {
				continue
			}
			if input[rA][cA] != '#' || input[rB][cB] != '#' {
				continue
			}
			counter++

		}
	}
	return counter / 2
}
