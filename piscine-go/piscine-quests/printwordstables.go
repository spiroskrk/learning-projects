package piscine

import "github.com/01-edu/z01"

func PrintWordsTables(a []string) {
	for _, word := range a {
		runes := []rune(word)
		for _, ch := range runes {
			z01.PrintRune(ch)
		}
		z01.PrintRune('\n')
	}
}
