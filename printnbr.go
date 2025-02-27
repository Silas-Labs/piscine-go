package piscine

import "github.com/01-edu/z01"

func PrintNbr(n int) {
	res := []rune{}
	for n > 0 {
		remainder := rune((n % 10) + '0')
		res = append(res, remainder)
		n /= 10
	}

	for x := len(res) - 1; x >= 0; x-- {
		z01.PrintRune(res[x])
	}
}
