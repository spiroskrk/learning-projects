package main

import (
	"os"

	"github.com/01-edu/z01"
)

func SortString(s string) string {
	r := []rune(s)
	for i := 0; i < len(r); i++ {
		for j := i + 1; j < len(r); j++ {
			if r[i] > r[j] {
				r[i], r[j] = r[j], r[i]
			}
		}
	}
	return string(r)
}

func printHelp() {
	help := "--insert\n  -i\n\t This flag inserts the string into the string passed as argument.\n" +
		"--order\n  -o\n\t This flag will behave like a boolean, if it is called it will order the argument."
	for _, r := range help {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		printHelp()
		return
	}

	var baseString string
	var insertValue string
	var isOrder bool

	for _, arg := range args {
		// FIX: Check if arg is empty before checking arg[0]
		if len(arg) == 0 {
			continue
		}

		if arg == "-h" || arg == "--help" {
			printHelp()
			return
		}

		if arg == "-o" || arg == "--order" {
			isOrder = true
			continue
		}

		if len(arg) >= 9 && arg[:9] == "--insert=" {
			insertValue = arg[9:]
			continue
		} else if len(arg) >= 3 && arg[:3] == "-i=" {
			insertValue = arg[3:]
			continue
		}

		if arg[0] == '-' {
			printHelp()
			return
		} else {
			// Only capture the first non-flag string as the base
			if baseString == "" {
				baseString = arg
			}
		}
	}

	result := baseString + insertValue

	if isOrder {
		result = SortString(result)
	}

	if result != "" {
		for _, r := range result {
			z01.PrintRune(r)
		}
		z01.PrintRune('\n')
	}
}
