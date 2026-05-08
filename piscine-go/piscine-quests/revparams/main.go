package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// 1. Get the arguments
	args := os.Args

	// 2. Start from the last argument (len - 1)
	// 3. Stop after index 1 (skipping index 0)
	for i := len(args) - 1; i >= 1; i-- {

		// Convert the current argument to runes for safe printing
		runes := []rune(args[i])

		for j := 0; j < len(runes); j++ {
			z01.PrintRune(runes[j])
		}

		// Print a newline after each argument
		z01.PrintRune('\n')
	}
}
