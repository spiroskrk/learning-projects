package piscine

import "github.com/01-edu/z01"

func PrintStr(s string) {
	b := []byte(s)
	for _, letter := range b {
		z01.PrintRune(rune(letter))
	}
}
