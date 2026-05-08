package piscine

import "github.com/01-edu/z01"

func PrintNbr(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}

	// 1. Handle the sign only once
	if n < 0 {
		z01.PrintRune('-')
	} else {
		// Flip positive to negative to handle the "Boss Level"
		// (The most negative int is deeper than the most positive)
		n = -n
	}

	// 2. Start the recursion
	showDigits(n)
}

func showDigits(n int) {
	// n is always negative here
	if n <= -10 {
		showDigits(n / 10)
	}

	// n % 10 gives a negative digit (e.g., -4),
	// so we negate it to get 4 for the ASCII math
	digit := -(n % 10)
	z01.PrintRune(rune(digit + '0'))
}
