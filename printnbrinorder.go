package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	var digits [10]int

	if n < 0 {
		return
	}

	for n > 0 {
		d := n % 10
		digits[d]++
		n /= 10
	}
	for i := 0; i < 10; i++ {
		for digits[i] > 0 {
			if digits[i] == 0 {
				z01.PrintRune('0')
			}
			z01.PrintRune(i)
			digits[i]--
		}
	}

}
