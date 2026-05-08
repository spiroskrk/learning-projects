package piscine

import "fmt"

func DealAPackOfCards(deck []int) {
	count := 1
	for player := 1; player <= 4; player++ {
		fmt.Printf("Player %d: %d, %d, %d\n", player, count, count+1, count+2)
		// fmt.Println()
		count += 3
	}
}
