package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// --- CORE QUAD LOGIC ---
func getQuad(x, y int, tl, tr, bl, br, hor, ver rune) string {
	if x <= 0 || y <= 0 {
		return ""
	}
	var result strings.Builder
	for row := 1; row <= y; row++ {
		for col := 1; col <= x; col++ {
			switch {
			case row == 1 && col == 1:
				result.WriteRune(tl)
			case row == 1 && col == x:
				result.WriteRune(tr)
			case row == y && col == 1:
				result.WriteRune(bl)
			case row == y && col == x:
				result.WriteRune(br)
			case row == 1 || row == y:
				result.WriteRune(hor)
			case col == 1 || col == x:
				result.WriteRune(ver)
			default:
				result.WriteString(" ")
			}
		}
		result.WriteString("\n")
	}
	return result.String()
}

func getSpecificQuad(name string, x, y int) string {
	switch {
	case strings.HasSuffix(name, "quadA"):
		return getQuad(x, y, 'o', 'o', 'o', 'o', '-', '|')
	case strings.HasSuffix(name, "quadB"):
		return getQuad(x, y, '/', '\\', '\\', '/', '*', '*')
	case strings.HasSuffix(name, "quadC"):
		return getQuad(x, y, 'A', 'A', 'C', 'C', 'B', 'B')
	case strings.HasSuffix(name, "quadD"):
		return getQuad(x, y, 'A', 'C', 'A', 'C', 'B', 'B')
	case strings.HasSuffix(name, "quadE"):
		return getQuad(x, y, 'A', 'C', 'C', 'A', 'B', 'B')
	}
	return ""
}

func main() {
	execName := os.Args[0]

	// 1. GENERATOR MODE (./quadA 5 3)
	isQuad := false
	for _, q := range []string{"quadA", "quadB", "quadC", "quadD", "quadE"} {
		if strings.HasSuffix(execName, q) {
			isQuad = true
			break
		}
	}
	if isQuad {
		if len(os.Args) != 3 {
			return
		}
		x, errX := strconv.Atoi(os.Args[1])
		y, errY := strconv.Atoi(os.Args[2])
		if errX != nil || errY != nil || x <= 0 || y <= 0 {
			return
		}
		fmt.Print(getSpecificQuad(execName, x, y))
		return
	}

	// 2. FACTORY MODE (go run main.go)
	stat, _ := os.Stdin.Stat()
	isPiped := (stat.Mode() & os.ModeCharDevice) == 0

	if !isPiped && len(os.Args) == 1 {
		fmt.Println("🛠️  Building Suite...")
		targets := []string{"quadA", "quadB", "quadC", "quadD", "quadE", "quadchecker"}
		for _, t := range targets {
			cmd := exec.Command("go", "build", "-o", t, "main.go")
			if err := cmd.Run(); err != nil {
				fmt.Printf("❌ %s failed: %v\n", t, err)
			} else {
				fmt.Printf("✅ %s ready\n", t)
			}
		}

		// NEW: Delete go.mod after building
		if err := os.Remove("go.mod"); err == nil {
			fmt.Println("🗑️  go.mod deleted.")
		}
		return
	}

	// 3. CHECKER MODE (./quadA 3 3 | ./quadchecker)
	input, err := io.ReadAll(os.Stdin)
	if err != nil || len(input) == 0 {
		fmt.Print("Not a quad function\n")
		return
	}

	content := string(input)

	// Note: Input printing has been removed as requested.

	lines := strings.Split(content, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}

	y := len(lines)
	if y == 0 {
		fmt.Print("Not a quad function\n")
		return
	}
	x := len([]rune(lines[0]))

	for _, line := range lines {
		if len([]rune(line)) != x {
			fmt.Print("Not a quad function\n")
			return
		}
	}

	var matches []string
	for _, name := range []string{"quadA", "quadB", "quadC", "quadD", "quadE"} {
		if content == getSpecificQuad(name, x, y) {
			matches = append(matches, fmt.Sprintf("[%s] [%d] [%d]", name, x, y))
		}
	}

	if len(matches) == 0 {
		fmt.Print("Not a quad function\n")
	} else {
		fmt.Println(strings.Join(matches, " || "))
	}
}
