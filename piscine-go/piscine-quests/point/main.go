package main

import (
	"github.com/01-edu/z01"
)

type point struct {
	x int
	y int
}

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

// Helper function to print a string rune by rune
func PrintStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

// Helper function to print a positive integer rune by rune
func PrintInt(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}
	// Logic to extract digits: 42 -> '4', '2'
	var digits []rune
	for n > 0 {
		digits = append([]rune{rune(n%10 + '0')}, digits...)
		n /= 10
	}
	for _, d := range digits {
		z01.PrintRune(d)
	}
}

func main() {
	points := &point{}

	setPoint(points)

	// Manual output: "x = 42, y = 21\n"
	PrintStr("x = ")
	PrintInt(points.x)
	PrintStr(", y = ")
	PrintInt(points.y)
	z01.PrintRune('\n')
}
