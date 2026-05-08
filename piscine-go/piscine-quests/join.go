package piscine

func Join(strs []string, sep string) string {
	// 1. If the slice is empty, return an empty string immediately
	if len(strs) == 0 {
		return ""
	}

	// 2. Initialize the output with the VERY FIRST element
	// This prevents a separator from appearing at the very beginning
	output := strs[0]

	// 3. Start the loop from the SECOND element (index 1)
	for i := 1; i < len(strs); i++ {
		// 4. Add the separator AND then the next string
		output += sep + strs[i]
	}

	return output
}
