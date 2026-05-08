package piscine

func Split(s, sep string) []string {
	var result []string
	word := ""
	sepLen := len(sep)
	// Handle empty separator or empty string edge cases
	if sepLen == 0 {
		return []string{s}
	}
	for i := 0; i < len(s); i++ {
		// 1. Check if the remaining string is long enough to hold the separator
		// 2. Check if the slice starting at i matches the separator
		if i <= len(s)-sepLen && s[i:i+sepLen] == sep {
			// Found a separator! Save the word if it's not empty
			if word != "" {
				result = append(result, word)
				word = ""
			}
			// Skip the index forward by the length of the separator (-1 because the loop adds 1)
			i += sepLen - 1
		} else {
			// Not a separator, just add the character to our current word
			word += string(s[i])
		}
	}
	// Final Flush: catch the last word after the last separator
	if word != "" {
		result = append(result, word)
	}
	return result
}
