package piscine

func IsAlpha(s string) bool {
	strInput := []rune(s)
	for i := 0; i < len(strInput); i++ {
		// If the character is outside the 'a' to 'z' range
		if (strInput[i] < 'a' || strInput[i] > 'z') && (strInput[i] < 'A' || strInput[i] > 'Z') && (strInput[i] < '0' || strInput[i] > '9') {
			return false
		}
	}
	return true
}
