package piscine

func AtoiBase(s string, base string) int {
	baseLen := 0
	// 1. Validate the base
	for i, ch := range base {
		if ch == '+' || ch == '-' {
			return 0
		}
		for j := i + 1; j < len(base); j++ {
			if base[i] == base[j] {
				return 0
			}
		}
		baseLen++
	}

	if baseLen < 2 {
		return 0
	}

	// 2. Convert the string s to int
	result := 0
	for _, charS := range s {
		// Find the numeric value of the character based on its position in the base
		val := -1
		for i, charB := range base {
			if charS == charB {
				val = i
				break
			}
		}

		// If a character in s is not in the base, it's technically invalid
		if val == -1 {
			return 0
		}

		// Shift the result and add the new value
		result = result*baseLen + val
	}

	return result
}
