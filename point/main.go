package main

import "github.com/01-edu/z01"

var num string = "x = 42, y = 21"

func main() {
	for _, v := range num {
		z01.PrintRune(v)
	}
	z01.PrintRune('\n')
}
