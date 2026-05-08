package engine

import "fmt"

func ValidateArgs(args []string) error {
	if len(args) != 3 {
		return fmt.Errorf("The program needs 2 arguments only.")
	}
	return nil
}
