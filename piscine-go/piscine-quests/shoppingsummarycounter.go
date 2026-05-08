package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	counts := make(map[string]int)
	start := 0

	// Manual iteration to catch every single segment
	for i := 0; i < len(str); i++ {
		if str[i] == ' ' {
			// Extract the segment (might be "")
			word := str[start:i]
			counts[word]++

			// Move start to the character after this space
			start = i + 1
		}
	}

	// Catch the final segment after the last space
	lastWord := str[start:]
	counts[lastWord]++

	return counts
}
