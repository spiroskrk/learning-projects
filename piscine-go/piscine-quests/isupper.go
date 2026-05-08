package piscine

func IsUpper(s string) bool {
	strInput := []rune(s)
	for i := 0; i < len(strInput); i++ {
		if strInput[i] < 'A' || strInput[i] > 'Z' {
			return false
		}
	}
	return true
}
