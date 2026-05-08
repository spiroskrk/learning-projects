package piscine

func IsLower(s string) bool {
	strInput := []rune(s)
	for i := 0; i < len(strInput); i++ {
		// If the character is outside the 'a' to 'z' range
		if strInput[i] < 'a' || strInput[i] > 'z' {
			return false
		}
	}
	return true
}
