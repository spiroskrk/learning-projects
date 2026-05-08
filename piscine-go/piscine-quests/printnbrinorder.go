package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	// Special case for zero
	if n == 0 {
		z01.PrintRune('0')
		return
	}

	// Tally array: index 0 stores how many 0s we find, index 1 for 1s, etc.
	var count [10]int

	// Step 1: Extract digits using math
	temp := n
	for temp > 0 {
		digit := temp % 10 // Get the last digit
		count[digit]++     // Increment the count for that digit
		temp = temp / 10   // Remove the last digit
	}

	// Step 2: Print in ascending order
	// Loop through our "tally" from 0 to 9
	for i := 0; i <= 9; i++ {
		// Print the digit 'i' as many times as it appeared in the number
		for j := 0; j < count[i]; j++ {
			z01.PrintRune(rune(i + '0'))
		}
	}
}
