package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(n int, base string) {
	baseLen := 0
	// Calculate length and check for validity
	for i, ch := range base {
		if ch == '+' || ch == '-' {
			printNV()
			return
		}
		// Check for uniqueness
		for j := i + 1; j < len(base); j++ {
			if base[i] == base[j] {
				printNV()
				return
			}
		}
		baseLen++
	}

	if baseLen < 2 {
		printNV()
		return
	}

	// Handle Negative Numbers
	// Use long long logic if you were in C, but in Go,
	// we handle the sign and work with the absolute value carefully.
	if n < 0 {
		z01.PrintRune('-')
	}

	solvee(n, base, baseLen)
}

func solvee(n int, base string, baseLen int) {
	// 1. Calculate the index (remainder)
	mod := n % baseLen
	if mod < 0 {
		mod = -mod // This is safe because mod is a small number (0 to baseLen)
	}

	// 2. Determine if there are more digits left to process
	if n/baseLen != 0 {
		// Pass the divided number as-is (even if negative)
		// This avoids the -(n/baseLen) overflow trap
		solvee(n/baseLen, base, baseLen)
	}

	// 3. Print the character at the index
	z01.PrintRune(rune(base[mod]))
}

func printNV() {
	z01.PrintRune('N')
	z01.PrintRune('V')
}
