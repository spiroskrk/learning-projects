package piscine

func Compact(ptr *[]string) int {
	// 1. Start from the end to avoid index shifting issues
	for i := len(*ptr) - 1; i >= 0; i-- {
		// 2. Access the element safely with (*ptr)[i]
		if (*ptr)[i] == "" {
			// 3. Re-slice the original slice through the pointer
			// This 'cuts out' the element at index i
			*ptr = append((*ptr)[:i], (*ptr)[i+1:]...)
		}
	}

	// 4. After the loop, only non-empty strings remain
	return len(*ptr)
}
