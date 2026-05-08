package piscine

func Abort(a, b, c, d, e int) int {
	intSlice := []int{a, b, c, d, e}
	SortIntegerTable(intSlice)
	middlePos := (len(intSlice) - 1) / 2
	return intSlice[middlePos]
}
