package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args
	buff := make([]byte, 100)
	if len(args) == 1 {
		for {
			n, _ := os.Stdin.Read(buff)
			for _, v := range string(buff[:n]) {
				z01.PrintRune(v)
			}
			z01.PrintRune('\n')
		}
	}

	if len(args) >= 2 {
		for _, v := range args[1:] {
			file, error := os.Open(v)
			if error != nil {
				for _, v := range error.Error() {
					z01.PrintRune(v)
				}
				z01.PrintRune('\n')
			} else {
				read, _ := file.Read(buff)
				for _, v := range string(buff[:read]) {
					z01.PrintRune(v)
				}
				z01.PrintRune('\n')
			}
			file.Close()
		}
	}
}
