package piscine

func MakeRange(min, max int) []int {
	if min >= max {
		return nil
	}
	output := make([]int, (max - min))
	for i := 0; i < (max - min); i++ {
		output[i] = min + i
	}
	return output
}
