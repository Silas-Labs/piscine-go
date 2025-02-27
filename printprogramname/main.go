package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	arguments := os.Args[0]
	lastSlash := 0
	for index, v := range arguments {
		if v == '/' {
			lastSlash = index
		}
	}
	for _, val := range arguments[lastSlash+1:] {
		z01.PrintRune(val)
	}
	z01.PrintRune('\n')
}
