package main

import (
	"fmt"
	"os"
)

func main() {
	inputs := os.Args[1:]
	wordsToLookFor := []string{"01", "galaxy", "galaxy 01"}
	for _, word := range inputs {
		for _, wordTo := range wordsToLookFor {
			if word == wordTo {
				fmt.Println("Alert!!!")
				return
			}
		}
	}
}
