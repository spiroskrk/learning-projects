package piscine

func ToUpper(s string) string {
	// 1. Convert string to a slice of runes so we can modify it
	// (Strings in Go are read-only)
	runes := []rune(s)

	for i := 0; i < len(runes); i++ {
		// 2. Only modify if it is between 'a' and 'z'
		if runes[i] >= 'a' && runes[i] <= 'z' {
			runes[i] = runes[i] - 32
		}
	}

	// 3. Convert the slice back into a string
	return string(runes)
}
