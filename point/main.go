package main

import "github.com/01-edu/z01"

type ptr struct {
	x int
	y int
}

func setPoint(ptr *ptr) {
	ptr.x = 42
	ptr.y = 21
}

func main() {
	points := ptr{}

	setPoint(&points)
	x := rune(points.x)
	y := rune(points.y)
	
	z01.PrintRune('x')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(x)
	z01.PrintRune(',')
	z01.PrintRune(' ')
	z01.PrintRune('y')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(y)
}
