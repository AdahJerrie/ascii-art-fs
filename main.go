package main

import (
	"fmt"
	"os"
)

func main() {
	bannerfile := "./banners/standard.txt"
	input := ""

	for _, args := range os.Args {
		if args == "shadow" || args == "thinkertoy" || args == "standard" {
			bannerfile = fmt.Sprintf("./banners/%s.txt", args)
			continue
		} else {
			input = args
			continue
		}
	}

	if len(os.Args) < 3 || len(os.Args) > 3 {
		fmt.Println("Usage: go run . [STRING] [BANNER]")
		fmt.Println("EX: go run . something standard")
		return

	}

	banner, err := LoadBanner(bannerfile)
	if err != nil {
		fmt.Println("error loading banner")
		return
	}

	invalidinput, err := ValidateInput(input)
	if err != nil {
		fmt.Println(invalidinput)
		return
	}

	generated := BuildArt(input, banner)

	fmt.Println(generated)
}
