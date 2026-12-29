package main

import (
	"fmt"
	"log"
	"strings"

	parser "aoc2026/internal/input"
)

func main() {
	input, err := parser.Read("inputs/day04.txt", "\n", parser.Identity)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(strings.Join(input, "")))
}

func part2(input string) int {
	for k := 1; k <= len(input); k++ {
		if isValidK(input, k) {
			return k
		}
	}
	return 0
}

func part1(input []string) int {
	count := 0
	for _, line := range input {
		for k := 1; k <= len(line); k++ {
			if isValidK(line, k) {
				count += k
				break
			}
		}
	}
	return count
}

// checks each i+k barcode position if the byte differs (false)
// or is equal (true)
func isValidK(barcode string, k int) bool {
	for start := 0; start < k; start++ {
		seen := byte(0) // reset
		for i := start; i < len(barcode); i += k {
			if barcode[i] == '?' {
				continue
			}
			if seen != 0 && seen != barcode[i] {
				return false
			}
			seen = barcode[i]
		}
	}
	return true
}
