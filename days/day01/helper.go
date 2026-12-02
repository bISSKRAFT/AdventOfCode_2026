package main

import (
	"cmp"
	"slices"
)

func sort(input []int, ascending bool) []entry {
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
			cmp.Or(a.key, b.key)
		}
		if ascending {
			return cmp.Compare(a.count, b.count)
		}
		return cmp.Compare(b.count, a.count)
	})
	return e
}

func extract(e []entry) int {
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
