package piscine

func SplitWhiteSpaces(s string) []string {
	var result []string
	var word []rune

	runes := []rune(s)

	for i := 0; i < len(runes); i++ {
		// Check if the current character is a "white space"
		if runes[i] == ' ' || runes[i] == '\t' || runes[i] == '\n' {
			// If we have characters in our buffer, "flush" them
			if len(word) > 0 {
				result = append(result, string(word))
				word = nil // Reset the buffer for the next word
			}
		} else {
			// If it's a normal character, add it to our current word
			word = append(word, runes[i])
		}
	}

	// Important: Flush the last word if the string didn't end with a space
	if len(word) > 0 {
		result = append(result, string(word))
	}

	return result
}
