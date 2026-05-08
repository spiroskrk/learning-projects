package engine

import (
	"fmt"
	"os"
)

func ReadInput(inputPath string) ([]byte, error) {
	content, err := os.ReadFile(inputPath)
	if err != nil {
		return nil, fmt.Errorf("A valid input file was not found.")
	}
	return content, nil
}

func WriteOutput(outputPath string, content []byte) error {
	if err := os.WriteFile(outputPath, content, 0644); err != nil {
		return fmt.Errorf("The output file could not be created or written.")
	}
	return nil
}
