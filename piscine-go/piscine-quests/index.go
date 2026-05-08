package piscine

func Index(s string, toFind string) int {
	strInpt := []rune(s)
	strToFind := []rune(toFind)

	// Edge case: empty string to find
	if len(strToFind) == 0 {
		return 0
	}

	// Loop through the main string
	// Notice the boundary: we stop when there isn't enough room left for strToFind
	for i := 0; i <= len(strInpt)-len(strToFind); i++ {

		match := true // Assume we found it at this index 'i'

		// Check every character of the 'needle'
		for j := 0; j < len(strToFind); j++ {
			if strInpt[i+j] != strToFind[j] {
				match = false // Mismatch! This index 'i' is not the one.
				break         // Stop the 'j' loop and move to the next 'i'
			}
		}

		// If after the 'j' loop match is still true, we found the first occurrence!
		if match {
			return i
		}
	}

	return -1 // If we finish both loops without returning, it's not there.
}
