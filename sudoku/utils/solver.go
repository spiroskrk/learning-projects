package sudoku

import (
	"fmt"
)

// SolveSudoku is the public Gatekeeper.
func SolveSudoku(board [][]int) error {
	size := len(board)

	if size == 0 {
		return fmt.Errorf("board cannot be empty")
	}

	// 1. Calculate Root/BoxSize
	root := 0
	for i := 1; i*i <= size; i++ {
		if i*i == size {
			root = i
			break
		}
	}
	if root == 0 {
		return fmt.Errorf("invalid size %d: must be a perfect square", size)
	}

	// 2. Validate Input using the helper function below
	if !isValidInput(board, size, root) {
		return fmt.Errorf("initial board has duplicate numbers")
	}

	// 3. Start Recursion
	if !solve(board, size, root) {
		return fmt.Errorf("no solution exists")
	}

	return nil
}

// solve is the recursive worker.
func solve(board [][]int, size, root int) bool {
	for row := 0; row < size; row++ {
		for col := 0; col < size; col++ {
			if board[row][col] == 0 {
				for num := 1; num <= size; num++ {
					if isSafe(board, row, col, num, size, root) {
						board[row][col] = num
						if solve(board, size, root) {
							return true
						}
						board[row][col] = 0
					}
				}
				return false
			}
		}
	}
	return true
}

// isSafe checks the rules.
func isSafe(board [][]int, row, col, num, size, root int) bool {
	// Check Row/Col
	for i := 0; i < size; i++ {
		if board[row][i] == num || board[i][col] == num {
			return false
		}
	}
	// Check Box
	startRow := row - (row % root)
	startCol := col - (col % root)
	for i := 0; i < root; i++ {
		for j := 0; j < root; j++ {
			if board[startRow+i][startCol+j] == num {
				return false
			}
		}
	}
	return true
}

// CountSolutions counts the number of valid solutions for a board,
// stopping early once it finds more than 'limit'.
// This is used to verify that a puzzle has exactly one unique solution.
func CountSolutions(board [][]int, limit int) int {
	size := len(board)
	if size == 0 {
		return 0
	}

	root := 0
	for i := 1; i*i <= size; i++ {
		if i*i == size {
			root = i
			break
		}
	}
	if root == 0 {
		return 0
	}

	count := 0
	countSolve(board, size, root, &count, limit)
	return count
}

// countSolve is the recursive worker that increments *count for each
// valid solution found, and stops searching once *count exceeds limit.
func countSolve(board [][]int, size, root int, count *int, limit int) bool {
	for row := 0; row < size; row++ {
		for col := 0; col < size; col++ {
			if board[row][col] == 0 {
				for num := 1; num <= size; num++ {
					if isSafe(board, row, col, num, size, root) {
						board[row][col] = num
						countSolve(board, size, root, count, limit)
						board[row][col] = 0

						// Early exit: we already found more than the limit
						if *count > limit {
							return true
						}
					}
				}
				return false // No valid number for this cell in this branch
			}
		}
	}
	// If we reach here, the board is fully filled — that's one solution
	*count++
	return *count > limit
}

// isValidInput checks the starting board.
func isValidInput(board [][]int, size, root int) bool {
	for r := 0; r < size; r++ {
		for c := 0; c < size; c++ {
			if board[r][c] != 0 {
				val := board[r][c]
				board[r][c] = 0 // Clear to check
				safe := isSafe(board, r, c, val, size, root)
				board[r][c] = val // Restore
				if !safe {
					return false
				}
			}
		}
	}
	return true
}
