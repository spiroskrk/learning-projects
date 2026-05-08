package piscine

import "github.com/01-edu/z01"

func EightQueens() {
	// The board array stores the row position (1-8) for each column index (0-7)
	var board [8]int
	solve(0, &board)
}

func solve(col int, board *[8]int) {
	// Base case: If we reached column 8, we found a valid solution
	if col == 8 {
		printBoard(board)
		return
	}

	// Try placing a queen in rows 1 through 8
	for row := 1; row <= 8; row++ {
		if isSafe(row, col, board) {
			board[col] = row    // Place queen
			solve(col+1, board) // Recurse to next column
			// Backtracking: when solve returns, the loop moves to the next 'row'
		}
	}
}

func isSafe(row, col int, board *[8]int) bool {
	// Check against all queens placed in previous columns
	for prevCol := 0; prevCol < col; prevCol++ {
		prevRow := board[prevCol]

		// 1. Check if same row
		if prevRow == row {
			return false
		}

		// 2. Check diagonals
		// If the distance between rows equals the distance between columns,
		// they are on the same diagonal.
		rowDiff := row - prevRow
		colDiff := col - prevCol

		// Absolute value check for diagonals
		if rowDiff == colDiff || rowDiff == -colDiff {
			return false
		}
	}
	return true
}

func printBoard(board *[8]int) {
	for i := 0; i < 8; i++ {
		// Convert the int row (1-8) to its rune equivalent ('1'-'8')
		z01.PrintRune(rune(board[i] + '0'))
	}
	z01.PrintRune('\n')
}
