package piscine

func Atoi(s string) int {
	res := 0
	isMinusFirst := false
	for i, c := range s {
		// 1. Convert character 'c' to its integer value
		// 2. Add it to 'res' using the * 10 logic
		if i == 0 && (c == '-' || c == '+') {
			if c == '-' {
				isMinusFirst = true
			}
			continue
		}
		digit := int(c - '0')
		if digit < 0 || digit > 9 {
			return 0
		}
		res = res*10 + digit
	}
	if isMinusFirst == true {
		res = res * (-1)
	}
	return res
}
