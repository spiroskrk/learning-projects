package piscine

func Unmatch(a []int) int {
	for _, ch := range a {
		count := 0
		for j := 0; j < len(a); j++ {
			if ch == a[j] {
				count++
			}
		}
		if count == 0 || count%2 == 1 {
			return ch
		}
	}
	return -1
}
