package piscine

import "github.com/01-edu/z01"

func JumpOver(str string) string {
	index := 2
	stri := ""
	for index <= len(str) {
		if string(str[index]) != "" {
			stri += string(str[index])
			z01.PrintRune('\n')
			index += 3
		} else {
			z01.PrintRune('\n')
		}
	}
	stri += "\n"
	return stri
}
