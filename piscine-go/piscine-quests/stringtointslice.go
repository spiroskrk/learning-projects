package piscine

func StringToIntSlice(str string) []int {
	inputRune := []rune(str)
	outputInt := []int{}
	if len(inputRune) < 1 {
		return nil
	}
	for _, rn := range inputRune {
		outputInt = append(outputInt, int(rn))
	}
	return outputInt
}
