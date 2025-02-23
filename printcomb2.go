package piscine

import "github.com/01-edu/z01"

func PrintComb2() {
	count := 0
	for v := '0'; v <= '9'; v++ {
		for w := '0'; w <= '9'; w++ {
			for x := '0'; x <= '9'; x++ {
				for y := '0'; y <= '9'; y++ {
					count++
					if count == 2 {
						if v == '9' && w == '9' && x == '9' && y == '9' {
							z01.PrintRune(v)
							z01.PrintRune(w)
							z01.PrintRune('\n')
						} else {
							z01.PrintRune(x)
							z01.PrintRune(y)
							z01.PrintRune(',')
							z01.PrintRune(' ')
						}
						count = 0
					} else {
						if v == '9' && w == '9' && x == '9' && y == '9' {
							z01.PrintRune(v)
							z01.PrintRune(w)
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
	}
}
