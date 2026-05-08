package piscine

func Map(f func(int) bool, a []int) []bool {
	resultSlice := make([]bool, len(a))
	for i, num := range a {
		resultSlice[i] = f(int(num))
	}
	return resultSlice
}
