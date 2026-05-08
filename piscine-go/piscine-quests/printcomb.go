package piscine

import "github.com/01-edu/z01"

func PrintComb() {
	for i := '0'; i <= '7'; i++ {
		for j := i + 1; j <= '8'; j++ {
			for z := j + 1; z <= '9'; z++ {
				z01.PrintRune(i)
				z01.PrintRune(j)
				z01.PrintRune(z)
				if !(i == '7' && j == '8' && z == '9') {
					z01.PrintRune(',')
					z01.PrintRune(' ')
				}
			}
		}
	}
	z01.PrintRune('\n')
}
