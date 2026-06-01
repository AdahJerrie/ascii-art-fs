package main

import "strings"

func BuildArt(input string, banner map[rune][]string) string {
	if input == "" {
		return input
	}

	split := SplitInput(input)

	var result strings.Builder

	for i, words := range split {
		if words == "" {
			if i < len(split)-1 {
				continue
			}
			result.WriteString("\n")
			continue
		}
		render := RenderLine(words, banner)
		for _, word := range render {
			result.WriteString(word)
			result.WriteString("\n")
		}
	}
	return result.String()
}
