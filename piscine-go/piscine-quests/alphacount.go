package piscine

func AlphaCount(s string) int {
	runes := []rune(s)
	sum := 0
	for i := 0; i < len(runes); i++ {
		if (runes[i] >= 'A' && runes[i] <= 'Z') || (runes[i] >= 'a' && runes[i] <= 'z') {
			sum++
		}
	}
	return sum
}
