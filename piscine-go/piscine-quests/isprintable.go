package piscine

func IsPrintable(s string) bool {
	strInput := []rune(s)
	for i := 0; i < len(strInput); i++ {
		if strInput[i] < 32 || strInput[i] > 126 {
			return false
		}
	}
	return true
}
