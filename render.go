package main

import "strings"

func RenderLine(input string, banner map[rune][]string) []string {
	render := []string{}

	for row := 0; row < 8; row++ {
		var result strings.Builder
		for _, char := range input {
			rendchar := banner[char][row]
			result.WriteString(rendchar)
		}
		render = append(render, result.String())
	}
	return render
}
