package piscine

func f(a, b int) int {
	if a > b {
		return 1
	} else if a < b {
		return -1
	}
	return 0
}

func IsSorted(f func(a, b int) int, a []int) bool {
	// We assume it's sorted until we find a reason it's not
	ascending := true
	descending := true

	for i := 0; i < len(a)-1; i++ {
		// If a[i] > a[i+1], it's NOT ascending
		if f(a[i], a[i+1]) > 0 {
			ascending = false
		}
		// If a[i] < a[i+1], it's NOT descending
		if f(a[i], a[i+1]) < 0 {
			descending = false
		}
	}

	return ascending || descending
}
