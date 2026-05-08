package piscine

func IterativeFactorial(nb int) int {
	if nb < 0 || nb > 20 {
		return 0
	}
	printNb := 1
	for i := 1; i <= nb; i++ {
		printNb *= i
	}
	return printNb
}
