package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args

	for x := len(args) - 1; x >= 1; x-- {
		for _, val := range args[x] {
			z01.PrintRune(val)
		}
		z01.PrintRune('\n')
	}
}
