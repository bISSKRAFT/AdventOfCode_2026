package main

import (
	"fmt"
	"log"

	parser "aoc2026/internal/input"
)

func main() {
	input, err := parser.Read("inputs/day04.txt", "\n", parser.Identity)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Part 1:", part1(input))
	// fmt.Println(part1([]string{"?rv"}))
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

func isValidK(barcode string, k int) bool {
	slots := make([]byte, k)
	for i := 0; i < len(barcode); i++ {
		if barcode[i] == '?' {
			continue
		}
		slot := i % k
		// 0 is sentinel value
		if slots[slot] != 0 && slots[slot] != barcode[i] {
			return false
		}
		slots[slot] = barcode[i]
	}
	return true
}
