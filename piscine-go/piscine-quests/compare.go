package piscine

func Compare(a, b string) int {
	firstSlice := []rune(a)
	secondSlice := []rune(b)

	index := 0
	for index < len(firstSlice) && index < len(secondSlice) {
		if firstSlice[index] < secondSlice[index] {
			return -1
		} else if firstSlice[index] > secondSlice[index] {
			return 1
		}
		index++
	}
	if len(firstSlice) < len(secondSlice) {
		return -1
	} else if len(firstSlice) > len(secondSlice) {
		return 1
	} else {
		return 0
	}
}
