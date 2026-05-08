package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	sudoku "sudoku/utils"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("--- Dynamic Sudoku System ---")
	fmt.Println("1st choice: Solve your own Sudoku Board")
	fmt.Println("2nd choice: How many solvable Sudoku boards would you like to print?")
	fmt.Print("\nEnter your choice (1 or 2): ")

	choiceStr, _ := reader.ReadString('\n')
	choiceStr = strings.TrimSpace(choiceStr)

	// Get the dynamic size N for both choices
	fmt.Print("Enter the board size N (e.g., 4, 9, 16): ")
	sizeInput, _ := reader.ReadString('\n')
	N, err := strconv.Atoi(strings.TrimSpace(sizeInput))
	if err != nil || N <= 0 {
		fmt.Println("Error: Invalid board size.")
		return
	}

	switch choiceStr {
	case "1":
		handleSolveOwn(reader, N)
	case "2":
		handleGenerateMultiple(reader, N)
	default:
		fmt.Println("Invalid choice. Please restart.")
	}
}

func handleSolveOwn(reader *bufio.Reader, N int) {
	fmt.Printf("\nEnter your %dx%d board (use 0 for empty, space-separated):\n", N, N)
	board := make([][]int, N)

	for i := 0; i < N; i++ {
		fmt.Printf("Row %d: ", i+1)
		line, _ := reader.ReadString('\n')
		nums := strings.Fields(line)

		if len(nums) != N {
			fmt.Printf("Error: Each row must have %d numbers.\n", N)
			return
		}

		board[i] = make([]int, N)
		for j := 0; j < N; j++ {
			val, _ := strconv.Atoi(nums[j])
			board[i][j] = val
		}
	}

	err := sudoku.SolveSudoku(board)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Println("\nSolution:")
		sudoku.PrintBoard(board)
	}
}

func handleGenerateMultiple(reader *bufio.Reader, N int) {
	fmt.Print("How many boards would you like? ")
	countStr, _ := reader.ReadString('\n')
	count, _ := strconv.Atoi(strings.TrimSpace(countStr))

	// Difficulty: We'll hide roughly 50% of the cells
	holes := (N * N) / 2

	for i := 1; i <= count; i++ {
		fmt.Printf("\n--- Board #%d (%dx%d) ---\n", i, N, N)
		puzzle, _ := sudoku.Generate(N, holes)
		sudoku.PrintBoard(puzzle)
	}
}
