package piscine

func LoafOfBread(s string) string {
	// 1. Initial length check (ignoring existing spaces)
	cleanLen := 0
	for _, r := range s {
		if r != ' ' {
			cleanLen++
		}
	}
	if cleanLen < 5 {
		return "Invalid Output\n"
	}

	// 2. Create a clean version of the string with NO spaces at all
	cleanStr := ""
	for i := 0; i < len(s); i++ {
		if s[i] != ' ' {
			cleanStr += string(s[i])
		}
	}

	res := ""
	// 3. Process the clean string in chunks of 6 (5 chars + 1 skipped)
	for i := 0; i < len(cleanStr); i += 6 {
		// Add up to 5 characters
		for j := 0; j < 5; j++ {
			if i+j < len(cleanStr) {
				res += string(cleanStr[i+j])
			}
		}

		// Check if there is a character to "skip" AND more characters after it
		// This prevents a trailing space at the very end of the string
		if i+6 < len(cleanStr) {
			res += " "
		}
	}

	return res + "\n"
}
