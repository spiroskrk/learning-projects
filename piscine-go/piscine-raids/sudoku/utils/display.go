package sudoku

import (
	"fmt"
	"math"
)

func PrintBoard(board [][]int) {
	size := len(board)
	root := int(math.Sqrt(float64(size)))

	// Determine how many digits the largest number has
	// For 9x9, it's 1 digit. For 16x16, it's 2 digits.
	padding := 1
	if size > 9 {
		padding = 2
	}

	for i := 0; i < size; i++ {
		if i > 0 && i%root == 0 {
			printHorizontalDivider(size, root, padding)
		}

		for j := 0; j < size; j++ {
			if j > 0 && j%root == 0 {
				fmt.Print("| ")
			}

			if board[i][j] == 0 {
				// Use the same padding for the dot
				fmt.Printf("%*s ", padding, ".")
			} else {
				// %*d allows us to pass the 'padding' variable dynamically
				fmt.Printf("%*d ", padding, board[i][j])
			}
		}
		fmt.Println()
	}
}

func printHorizontalDivider(size, root, padding int) {
	// Calculate the width of the line based on the padding used
	charPerCell := padding + 1
	totalWidth := (size * charPerCell) + (root * 2) - 2

	for k := 0; k < totalWidth; k++ {
		fmt.Print("-")
	}
	fmt.Println()
}
