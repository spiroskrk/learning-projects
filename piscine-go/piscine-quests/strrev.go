package piscine

func StrRev(s string) string {
	runes := []rune(s)

	i := 0
	j := len(runes) - 1

	for i < j {
		temp := runes[i]
		runes[i] = runes[j]
		runes[j] = temp
		i++
		j--
	}

	return string(runes)
}
