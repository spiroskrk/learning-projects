package sudoku

import (
	"math/rand" // No more time import needed for simple seeding!
)

func Generate(size int, difficulty int) ([][]int, [][]int) {
	var board [][]int
	var root int

	// Calculate root
	root = 0
	for i := 1; i*i <= size; i++ {
		if i*i == size {
			root = i
		}
	}

	// Retry loop: random diagonal fills don't always produce a solvable board,
	// especially on smaller sizes like 4x4. We retry until we get one.
	for {
		// 1. Initialize empty board
		board = make([][]int, size)
		for i := range board {
			board[i] = make([]int, size)
		}

		// 2. Fill diagonal boxes
		for i := 0; i < size; i += root {
			fillBox(board, i, i, root)
		}

		// 3. Fill the rest of the board using the Solver
		err := SolveSudoku(board)
		if err == nil {
			break // Successfully generated a full board
		}
		// Solver failed — retry with new random diagonals
	}

	// 4. Save the solution
	solution := copyBoard(board)

	// 5. Poke Holes (preserving unique solution)
	pokeHoles(board, difficulty)

	return board, solution
}

func fillBox(board [][]int, row, col, root int) {
	// rand.Perm(9) returns a slice like [3, 0, 8, 1, 5, 4, 7, 2, 6]
	nums := rand.Perm(root * root)
	index := 0
	for i := 0; i < root; i++ {
		for j := 0; j < root; j++ {
			board[row+i][col+j] = nums[index] + 1
			index++
		}
	}
}

// pokeHoles randomly removes cells from the board to create the puzzle,
// while ensuring the puzzle retains exactly ONE unique solution.
// It attempts to remove 'count' cells, but skips any removal that would
// create multiple solutions.
func pokeHoles(board [][]int, count int) {
	size := len(board)

	// Build a list of all cell positions and shuffle them.
	// This avoids infinite loops when many cells can't be removed.
	cells := make([][2]int, 0, size*size)
	for r := 0; r < size; r++ {
		for c := 0; c < size; c++ {
			cells = append(cells, [2]int{r, c})
		}
	}
	rand.Shuffle(len(cells), func(i, j int) {
		cells[i], cells[j] = cells[j], cells[i]
	})

	removed := 0
	for _, cell := range cells {
		if removed >= count {
			break
		}

		r, c := cell[0], cell[1]
		if board[r][c] == 0 {
			continue
		}

		// Temporarily remove the number
		backup := board[r][c]
		board[r][c] = 0

		// Check if the puzzle still has exactly one solution
		// We work on a copy so the counter doesn't corrupt our board
		tempBoard := copyBoard(board)
		if CountSolutions(tempBoard, 1) != 1 {
			// Multiple solutions — restore the cell
			board[r][c] = backup
		} else {
			removed++
		}
	}
}

// copyBoard creates a "Deep Copy" of the 2D slice.
// This is critical because in Go, slices are references.
// If you just do 'solution := board', changing one will change the other!
func copyBoard(board [][]int) [][]int {
	size := len(board)
	duplicate := make([][]int, size)
	for i := range board {
		duplicate[i] = make([]int, size)
		copy(duplicate[i], board[i])
	}
	return duplicate
}
