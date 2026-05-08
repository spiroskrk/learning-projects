package main

import (
	"fmt"
	"os"
)

// Manual atoi to convert string to int
func parseNumber(s string) int64 {
	var n int64
	for _, ch := range s {
		if ch >= '0' && ch <= '9' {
			n = n*10 + int64(ch-'0')
		}
	}
	return n
}

func main() {
	args := os.Args[1:]

	// Basic check for -c flag and its value
	if len(args) < 2 || args[0] != "-c" {
		return
	}

	offset := parseNumber(args[1])
	fileNames := args[2:]
	hasError := false

	for i, name := range fileNames {
		file, err := os.Open(name)
		if err != nil {
			// Print error and move to next file
			fmt.Printf("%v\n", err)
			hasError = true
			continue
		}

		// 1. Print Header (with extra newline if not the first file)
		if i > 0 {
			fmt.Printf("\n")
		}
		fmt.Printf("==> %s <==\n", name)

		// 2. Seek to the correct position
		info, _ := file.Stat()
		size := info.Size()

		if size > offset {
			file.Seek(-offset, 2) // 2 is io.SeekEnd
		} else {
			file.Seek(0, 0) // 0 is io.SeekStart
		}

		// 3. Manual Pump to Stdout
		buffer := make([]byte, 4096)
		for {
			n, _ := file.Read(buffer)
			if n == 0 {
				break
			}
			os.Stdout.Write(buffer[:n])
		}

		file.Close()
	}

	// 4. Set exit status if any file failed
	if hasError {
		os.Exit(1)
	}
}
