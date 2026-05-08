package piscine

func SortWordArr(a []string) {
	n := len(a)
	for i := 0; i < n-1; i++ {
		// Technique: Swapped Flag (Optimization)
		swapped := false

		for j := 0; j < n-i-1; j++ {
			// Compare strings directly using ASCII logic
			if a[j] > a[j+1] {
				// Technique: Tuple-style Swap
				a[j], a[j+1] = a[j+1], a[j]
				swapped = true
			}
		}

		// If no two elements were swapped by inner loop, then break
		if !swapped {
			break
		}
	}
}
