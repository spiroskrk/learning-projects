package piscine

func JumpOver(str string) string {
	outputStr := ""
	if len(str) < 3 {
		return "\n"
	}
	for i := 2; i < len(str); i += 3 {
		outputStr += string(str[i])
	}
	outputStr += "\n"
	return outputStr
}
