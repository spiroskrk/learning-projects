package piscine

func TrimAtoi(s string) int {
	runes := []rune(s)
	number := []byte{}
	isNegative := false
	isNumberFirst := false
	for _, ch := range runes {
		characterToStr := string(ch)
		if ch == '-' && isNumberFirst == false {
			isNegative = true
		}
		if IsNumeric(characterToStr) {
			number = append(number, byte(ch))
			isNumberFirst = true
		}
	}
	if len(number) == 0 {
		return 0
	}
	result := 0
	for _, nu := range number {
		result = (result * 10) + int(nu-'0')
	}

	if isNegative {
		return (-1 * result)
	} else {
		return result
	}
}
