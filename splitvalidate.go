package main

import (
	"errors"
	"strings"
)

func SplitInput(input string) []string {
	return strings.Split(input, "\\n")
}

func ValidateInput(input string) (rune, error) {

	for _, char := range input {
		if char < 32 || char > 126 {
			return char, errors.New("invalid ascii char")
		}
	}
	return 0, nil
}
