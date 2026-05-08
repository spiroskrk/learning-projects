package piscine

// ConvertBase manually converts a string nbr from baseFrom to baseTo
func ConvertBase(nbr, baseFrom, baseTo string) string {
	// 1. Convert baseFrom string to a decimal (int)
	decimalValue := 0
	bFromLen := len(baseFrom)

	for _, char := range nbr {
		index := 0
		// Find the index of the current digit in the baseFrom string
		for i, baseChar := range baseFrom {
			if char == baseChar {
				index = i
				break
			}
		}
		decimalValue = decimalValue*bFromLen + index
	}

	// 2. If the value is 0, just return the first character of the target base
	if decimalValue == 0 {
		return string(baseTo[0])
	}

	// 3. Convert the decimal value to the baseTo
	result := ""
	bToLen := len(baseTo)
	for decimalValue > 0 {
		remainder := decimalValue % bToLen
		result = string(baseTo[remainder]) + result
		decimalValue /= bToLen
	}

	return result
}
