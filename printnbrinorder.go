package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	quotient := n
	remainder := 0
	numbers := []rune{}
	if n < 10 && n >= 0 {
		z01.PrintRune(rune(n + '0'))
		return
	}
	for {
		if quotient != 0 {
			remainder = quotient % 10
			quotient /= 10
			numbers = append(numbers, rune(remainder+'0'))
		} else {
			break
		}
	}
	for x := 0; x <= 9; x++ {
		for _, value := range numbers {
			if value == rune(x+'0') {
				z01.PrintRune(value)
			}
		}
	}
}
