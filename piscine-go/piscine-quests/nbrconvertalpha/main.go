package main

import (
	"os"

	"github.com/01-edu/z01"
)

// Simple Atoi to convert string to positive integer
func basicAtoi(s string) int {
	res := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return -1 // Invalid integer
		}
		res = res*10 + int(r-'0')
	}
	return res
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		return
	}

	isUpper := false
	startIdx := 0

	// Check for the flag
	if args[0] == "--upper" {
		isUpper = true
		startIdx = 1
	}

	for i := startIdx; i < len(args); i++ {
		n := basicAtoi(args[i])

		// Valid alphabet positions are 1 to 26
		if n >= 1 && n <= 26 {
			var char rune
			if isUpper {
				// 'A' is 65. Position 1 should be 65, so 65 + 1 - 1
				char = rune(64 + n)
			} else {
				// 'a' is 97. Position 1 should be 97, so 96 + 1
				char = rune(96 + n)
			}
			z01.PrintRune(char)
		} else {
			// Invalid number or not an integer
			z01.PrintRune(' ')
		}
	}
	z01.PrintRune('\n')
}
