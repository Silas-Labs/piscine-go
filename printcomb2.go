package piscine

import "github.com/01-edu/z01"

func PrintComb2() {
	count := 0
	for x := '0'; x <= '9'; x++ {
		for y := '0'; y <= '9'; y++ {
			count++
			if count == 2 {
				if x == '9' && y == '9' {
					z01.PrintRune(x)
					z01.PrintRune(y)
					z01.PrintRune('\n')
				} else {
					z01.PrintRune(x)
					z01.PrintRune(y)
					z01.PrintRune(',')
					z01.PrintRune(' ')
				}
				count = 0
			} else {
				if x == '9' && y == '9' {
					z01.PrintRune(x)
					z01.PrintRune(y)
					z01.PrintRune('\n')
				} else {
					z01.PrintRune(x)
					z01.PrintRune(y)
					z01.PrintRune(' ')
				}
			}
		}
	}
}
