package piscine

func ForEach(PrintNbr func(int), a []int) {
	for _, num := range a {
		PrintNbr(num)
	}
}
