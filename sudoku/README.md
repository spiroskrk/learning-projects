# 🧩 Dynamic Sudoku System

A command-line Sudoku solver and generator written in **Go**, supporting dynamic board sizes (4×4, 9×9, 16×16, and any N×N where N is a perfect square).

---

## 📖 What is Sudoku?

Sudoku is a logic-based number-placement puzzle. The objective is to fill a grid so that **every row, every column, and every box** contains all of the numbers from 1 to N exactly once.

### Standard Rules (9×9 Board)

1. **Row Rule** — Each row must contain the digits 1–9 with no repetition.
2. **Column Rule** — Each column must contain the digits 1–9 with no repetition.
3. **Box Rule** — Each of the nine 3×3 sub-grids (called "boxes") must contain the digits 1–9 with no repetition.

> For a general N×N board, the digits are 1–N and the boxes are √N × √N.
> For example, a 16×16 board uses digits 1–16 with 4×4 boxes.

### Example — 9×9 Puzzle

```
 .  5  . | .  .  4 | .  .  7
 .  .  3 | .  .  . | .  .  .
 .  .  . | 6  .  . | 8  .  .
---------+---------+---------
 .  .  . | .  .  . | .  4  .
 7  .  8 | .  .  . | 1  .  5
 .  2  . | .  .  . | .  .  .
---------+---------+---------
 .  .  1 | .  .  6 | .  .  .
 .  .  . | .  .  . | 3  .  .
 5  .  . | 2  .  . | .  9  .
```

Each `.` represents an empty cell that the solver must fill.

### Example — Solved Board

```
 8  5  6 | 1  9  4 | 2  3  7
 1  7  3 | 5  8  2 | 9  6  4
 2  4  9 | 6  3  7 | 8  5  1
---------+---------+---------
 6  1  5 | 9  7  3 | 4  4  8
 7  9  8 | 4  6  2 | 1  3  5
 3  2  4 | 8  5  1 | 7  6  9
---------+---------+---------
 4  3  1 | 7  4  6 | 5  8  2
 9  6  2 | 8  1  5 | 3  7  4
 5  8  7 | 2  4  9 | 6  9  3
```

Every row, column, and 3×3 box now contains the digits 1–9 exactly once.

---

## 🏗️ Project Structure

```
sudoku/
├── go.mod              # Go module definition (Go 1.22)
├── main.go             # Interactive CLI entry point
├── README.md           # This file
├── test/
│   └── test.go         # Demo/test program
└── utils/
    ├── display.go      # Pretty-print boards with box dividers
    ├── generator.go    # Generate random solvable puzzles
    └── solver.go       # Backtracking solver with validation
```

---

## ⚙️ How the Solver Works

The solver in `utils/solver.go` uses a **recursive backtracking** algorithm — one of the most classic and reliable approaches for solving constraint-satisfaction problems like Sudoku.

### Algorithm Step-by-Step

```
START
  │
  ▼
┌──────────────────────────┐
│  Scan the board for the  │
│  first empty cell (== 0) │
└────────────┬─────────────┘
             │
      ┌──────┴──────┐
      │ Empty cell  │
      │  found?     │
      └──────┬──────┘
         Yes │          No ──► Board is COMPLETE ✅
             ▼
  ┌─────────────────────┐
  │ Try numbers 1 to N  │ ◄─── (N = board size, e.g. 9)
  └──────────┬──────────┘
             │
             ▼
  ┌─────────────────────┐
  │  Is number SAFE?    │──── No ──► Try next number
  │  (row/col/box check)│
  └──────────┬──────────┘
          Yes│
             ▼
  ┌─────────────────────┐
  │  Place number and   │
  │  RECURSE on the     │
  │  rest of the board  │
  └──────────┬──────────┘
             │
      ┌──────┴──────┐
      │  Recursion  │
      │  succeeded? │
      └──────┬──────┘
         Yes │          No ──► UNDO placement (set cell
             ▼                 back to 0) and BACKTRACK
        Return TRUE
```

### The Three Safety Checks (`isSafe`)

Before placing a number, the solver verifies it doesn't violate any rule:

| Check       | Description                                                       |
|-------------|-------------------------------------------------------------------|
| **Row**     | No other cell in the same row has this number                     |
| **Column**  | No other cell in the same column has this number                  |
| **Box**     | No other cell in the same √N×√N sub-grid has this number         |

```go
// Pseudocode for isSafe:
for each cell in the same row  → if it has our number, return false
for each cell in the same col  → if it has our number, return false
for each cell in the same box  → if it has our number, return false
return true  // safe to place
```

### Input Validation

Before solving, `SolveSudoku()` performs validation:

1. **Empty board check** — Rejects size-0 boards.
2. **Perfect square check** — Board size N must be a perfect square (4, 9, 16, …) so that √N×√N boxes can be formed.
3. **Duplicate check** — Scans every pre-filled cell to ensure the starting board doesn't already break Sudoku rules.

---

## 🎲 How the Generator Works

The generator in `utils/generator.go` creates random, solvable puzzles using this strategy:

```
1. Create an empty N×N board
2. Fill the DIAGONAL boxes with random permutations
   (diagonal boxes don't overlap, so they can't conflict)
3. Use the SOLVER to complete the rest of the board
4. Save the completed board as the solution
5. "Poke holes" — randomly remove cells to create the puzzle
```

### Why Fill Diagonal Boxes First?

The √N×√N boxes along the diagonal (top-left, center, bottom-right in a 9×9) **do not share any row or column with each other**. This means they can be filled independently with random numbers, giving the solver a head start and adding randomness to the output.

### Unique Solution Guarantee

A proper Sudoku puzzle must have **exactly one valid solution**. The generator enforces this:

1. After building the complete solved board, it shuffles all cell positions randomly.
2. For each cell, it **tentatively removes** the number.
3. It then runs a **solution counter** (`CountSolutions`) on the resulting board.
4. If the board still has **exactly 1 solution** → the removal is kept.
5. If the board now has **multiple solutions** → the number is **restored**.

This means the generator may remove *fewer* cells than requested if doing so would break uniqueness. The result is always a valid, uniquely-solvable puzzle.

```
For each cell (in random order):
  Remove number → Count solutions
    ├── Exactly 1 solution  → Keep the hole ✓
    └── Multiple solutions  → Restore the number ✗
```

### Difficulty Control

The `difficulty` parameter controls the **target** number of cells to remove. The actual number removed may be lower to preserve uniqueness. By default, the CLI targets ~50% of cells:

```go
holes := (N * N) / 2
```

---

## 🖥️ How the Display Works

The display module in `utils/display.go` pretty-prints any N×N board:

- Dynamically adjusts **padding** based on board size (1 digit for 9×9, 2 digits for 16×16).
- Inserts **horizontal dividers** every √N rows.
- Inserts **vertical dividers** (`|`) every √N columns.
- Shows empty cells as `.` instead of `0`.

---

## 🚀 Usage

### Build and Run

```bash
go build -o sudoku .
./sudoku
```

### Option 1 — Solve Your Own Board

```
Enter your choice (1 or 2): 1
Enter the board size N (e.g., 4, 9, 16): 9
Enter your 9x9 board (use 0 for empty, space-separated):
Row 1: 5 3 0 0 7 0 0 0 0
Row 2: 6 0 0 1 9 5 0 0 0
...
```

### Option 2 — Generate Random Puzzles

```
Enter your choice (1 or 2): 2
Enter the board size N (e.g., 4, 9, 16): 9
How many boards would you like? 3
```

This prints 3 randomly generated 9×9 Sudoku puzzles.

---

## 📦 Dependencies

- **Go 1.22+** (uses auto-seeded `math/rand`)
- No external dependencies

---

## 📝 License

This project is for educational purposes.