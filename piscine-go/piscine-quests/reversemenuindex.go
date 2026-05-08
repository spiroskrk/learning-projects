package piscine

func ReverseMenuIndex(menu []string) []string {
	length := 0
	for i := range menu {
		length = i + 1
	}
	result := make([]string, length)
	for i := 0; i < length; i++ {
		result[i] = menu[length-1-i]
	}
	return result
}
