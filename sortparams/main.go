package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]

	for x := 0; x <= len(args)-1; x++ {
		for y := 0; y < len(args)-x-1; y++ {
			if args[y] > args[y+1] {
				args[y], args[y+1] = args[y+1], args[y]
			}
		}
	}
	for x := 0; x < len(args); x++ {
		for _, val := range args[x] {
			z01.PrintRune(val)
		}
		z01.PrintRune('\n')
	}

}
