package piscine

func Rot14(s string) string {
	inputStr := []rune(s)
	outputStr := []rune{}
	for _, chr := range inputStr {
		if chr >= 'a' && chr <= 'z' {
			newChar := (chr-'a'+14)%26 + 'a'
			outputStr = append(outputStr, newChar)
		} else if chr >= 'A' && chr <= 'Z' {
			newChar := (chr-'A'+14)%26 + 'A'
			outputStr = append(outputStr, newChar)
		} else {
			outputStr = append(outputStr, chr)
		}
	}
	return string(outputStr)
}
