package piscine

func CountIf(f func(string) bool, tab []string) int {
	counter := 0
	for _, ch := range tab {
		if f(ch) {
			counter++
		}
	}
	return counter
}
