package main

import (
	"github.com/01-edu/z01.PrintRune"
 	"os"
)
func main() {
	arguments := os.Args
	for _, v := range arguments[0] {
		z01.PrintRune(v)
	}
}
