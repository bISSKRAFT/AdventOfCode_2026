package parser

import (
	"fmt"
	"os"
	"strings"
)

func Read[T any](path string, delimiter string, parser func(string) (T, error)) ([]T, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("Error during parsing file %s: %w", path, err)
	}
	trimmed := strings.TrimRight(string(data), "\r\n")
	tokens := strings.Split(trimmed, delimiter)
	token_len := len(tokens)
	out := make([]T, 0, token_len)
	for i, token := range tokens {
		value, err := parser(token)
		if err != nil {
			return nil, fmt.Errorf("Token %d of %d (%q): %w", i, token_len-1, token, err)
		}
		out = append(out, value)
	}
	return out, nil
}

func DayPath(day int8) {
	fmt.Errorf("Not implemented!")
}

func Identity(s string) (string, error) {
	return s, nil
}
