package piscine

func BasicJoin(elems []string) string {
	var output string
	for strNum := 0; strNum < len(elems); strNum++ {
		output += elems[strNum]
	}
	return output
}
