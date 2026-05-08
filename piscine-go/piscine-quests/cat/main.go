package main

import (
	"io"
	"os"

	"github.com/01-edu/z01"
)

// Helper to print strings using z01
func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func main() {
	// 1. Handle Stdin (No arguments)
	// If you run: go run .
	// It should read what you type until you press Ctrl+C or Ctrl+D
	if len(os.Args) == 1 {
		io.Copy(os.Stdout, os.Stdin)
		return
	}
	// 2. Handle Multiple Arguments
	// We loop through everything after the program name
	for _, arg := range os.Args[1:] {
		file, err := os.Open(arg)
		if err != nil {
			// According to your example, it wants an "ERROR" prefix
			printStr("ERROR: ")
			printStr(err.Error()) // err.Error() gives "open abc: no such file..."
			z01.PrintRune('\n')
			// Note: Usually cat continues to the next file even if one fails
			os.Exit(1)
		}
		// 3. Copy content
		io.Copy(os.Stdout, file)
		file.Close() // Close immediately in the loop instead of defer
	}
}
