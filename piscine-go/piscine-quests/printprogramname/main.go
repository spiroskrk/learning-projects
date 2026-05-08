package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// 1. Capture the program path
	s := os.Args[0]

	// 2. Convert the string to a rune slice for safety
	runes := []rune(s)

	// 3. Find the index of the last slash (handle both / and \)
	start := 0
	for i := len(runes) - 1; i >= 0; i-- {
		if runes[i] == '/' || runes[i] == '\\' {
			start = i + 1
			break
		}
	}

	// 4. Print every character from the start index to the end
	for i := start; i < len(runes); i++ {
		z01.PrintRune(runes[i])
	}

	// 5. Print the required newline
	z01.PrintRune('\n')
}
