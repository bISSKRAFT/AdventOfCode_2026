package main

type (
	pair  struct{ left, right int }
	point struct{ row, col int }
)

func isSquare(input []string, p pair, crtRow int) bool {
	s := p.right - p.left
	if s <= 0 || crtRow+s >= len(input) {
		return false
	}

	bottom := input[crtRow+s]
	return bottom[p.left] == '#' && bottom[p.right] == '#'
}
