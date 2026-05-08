package piscine

func BasicAtoi2(s string) int {
	res := 0
	for _, c := range s {
		// 1. Convert character 'c' to its integer value
		// 2. Add it to 'res' using the * 10 logic
		digit := int(c - '0')
		if digit < 0 || digit > 9 {
			return 0
		}
		res = res*10 + digit

	}
	return res
}
