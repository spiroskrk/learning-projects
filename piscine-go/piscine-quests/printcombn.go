package piscine

import "github.com/01-edu/z01"

func PrintCombN(n int) {
	// A "buffer" to hold our digits as we build them
	combination := make([]int, n)
	generateComb(0, 0, n, combination)
	z01.PrintRune('\n')
}

func generateComb(level, start, n int, comb []int) {
	// Base Case: We have filled all n positions
	if level == n {
		printResult(comb)
		// Check if this is the very last possible combination to avoid extra comma
		// The last combination always looks like 9-n, ..., 7, 8, 9 (e.g., 789 for n=3)
		if !isLast(comb, n) {
			z01.PrintRune(',')
			z01.PrintRune(' ')
		}
		return
	}

	// Recursive Step: Try every digit from 'start' to 9
	for i := start; i <= 9; i++ {
		comb[level] = i
		generateComb(level+1, i+1, n, comb)
	}
}

func printResult(comb []int) {
	for _, digit := range comb {
		z01.PrintRune(rune(digit + '0'))
	}
}

func isLast(comb []int, n int) bool {
	// For n=3, the last one is 789.
	// Logic: The last digit must be 9, the one before 8, etc.
	for i := 0; i < n; i++ {
		if comb[i] != (10 - n + i) {
			return false
		}
	}
	return true
}
