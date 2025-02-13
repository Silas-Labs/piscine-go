package main

import (
	"os"

	"github.com/01-edu/z01.PrintRune"
)

func main() {
	arguments := os.Args
	for _, v := range arguments[0] {
		z01.PrintRune(v)
	}
}
