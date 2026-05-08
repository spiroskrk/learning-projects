package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	// 1. Check if the user forgot the argument
	if len(os.Args) < 2 {
		fmt.Println("File name missing")
		return
	}

	// 2. Check if the user provided too many arguments
	if len(os.Args) > 2 {
		fmt.Println("Too many arguments")
		return
	}

	// 3. Open the file
	file, err := os.Open(os.Args[1])
	if err != nil {
		// If the file doesn't exist, we print the error
		fmt.Println(err.Error())
		return
	}
	defer file.Close() // Good practice: close the file when main is done

	// 4. Copy the file content to Standard Output (the terminal)
	io.Copy(os.Stdout, file)
}
