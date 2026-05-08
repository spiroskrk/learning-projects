package piscine

func Sqrt(nb int) int {
	if nb <= 0 {
		return 0
	} else if nb == 1 {
		return 1
	}

	for i := 2; i*i <= nb; i++ {
		if i*i == nb {
			return i
		}
	}
	return 0
}
