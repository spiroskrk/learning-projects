package main

import (
	"os"

	"github.com/01-edu/z01"
)

func isVowel(r rune) bool {
	return r == 'a' || r == 'e' || r == 'i' || r == 'o' || r == 'u' ||
		r == 'A' || r == 'E' || r == 'I' || r == 'O' || r == 'U'
}

func main() {
	args := os.Args[1:]
	if len(args) < 1 {
		z01.PrintRune('\n')
		return
	}

	// 1. Collect all vowels from all arguments
	var vowels []rune
	for _, arg := range args {
		for _, char := range arg {
			if isVowel(char) {
				vowels = append(vowels, char)
			}
		}
	}

	// 2. Reverse the collected vowels
	for i, j := 0, len(vowels)-1; i < j; i, j = i+1, j-1 {
		vowels[i], vowels[j] = vowels[j], vowels[i]
	}

	// 3. Replace and Print
	vowelIdx := 0
	for i, arg := range args {
		for _, char := range arg {
			if isVowel(char) {
				// Print the mirrored vowel
				z01.PrintRune(vowels[vowelIdx])
				vowelIdx++
			} else {
				// Print the original consonant/character
				z01.PrintRune(char)
			}
		}
		// Print space between arguments, but not after the last one
		if i < len(args)-1 {
			z01.PrintRune(' ')
		}
	}
	z01.PrintRune('\n')
}
