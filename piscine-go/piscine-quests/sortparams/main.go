package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// 1. Get arguments (skipping the program name)
	args := os.Args[1:]

	// 2. Bubble Sort the arguments
	for i := 0; i < len(args)-1; i++ {
		for j := i + 1; j < len(args); j++ {
			// Compare strings based on ASCII value
			if args[i] > args[j] {
				// Swap the elements
				args[i], args[j] = args[j], args[i]
			}
		}
	}

	// 3. Print the sorted arguments
	for i := 0; i < len(args); i++ {
		runes := []rune(args[i])
		for j := 0; j < len(runes); j++ {
			z01.PrintRune(runes[j])
		}
		z01.PrintRune('\n')
	}
}
