package main

import (
	"github.com/01-edu/z01"
)

type ptr struct {
	x int
	y int
}

func setPoint(val *ptr) {
	val.x = 42
	val.y = 21
}

func main() {
	points := &ptr{}
	setPoint(points)
	printStr("x = ")
	printRune(points.x/10)
	printRune(points.x%10)
	printStr(", y = ")
	printRune(points.y/10)
	printRune(points.y%10)
	z01.PrintRune('\n')
	
}

func printRune(nbr int) {
	Arune := '0'
	for i:= 0; i < nbr;i++ {
		Arune++
	}
	z01.PrintRune(Arune)
}

func printStr(s string) {
	for _, char := range s {
		z01.PrintRune(char)
	}
}