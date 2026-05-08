package piscine

func Capitalize(s string) string {
	runes := []rune(s)
	isNewWord := true
	for i := 0; i < len(runes); i++ {
		charToStr := string(runes[i])
		if IsAlpha(charToStr) {
			if isNewWord {
				if IsLower(charToStr) {
					runes[i] -= 32
				}
				isNewWord = false
			} else {
				if runes[i] >= 'A' && runes[i] <= 'Z' {
					runes[i] += 32
				}
			}
		} else {
			isNewWord = true
		}
	}
	return string(runes)
}
