package main

import "github.com/01-edu/z01"

type ptr struct {
	x int
	y int
}

func setPoint(val *ptr) {
	val.x = 42
	val.y = 21
}

func main() {
	points := ptr{}
	setPoint(&points)
	x := points.x
	y := points.y
	z01.PrintRune('x')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')
	changeNo(x)
	z01.PrintRune(' ')
	z01.PrintRune(',')
	z01.PrintRune(' ')
	z01.PrintRune('y')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')
	changeNo(y)
	z01.PrintRune(' ')
	z01.PrintRune('\n')
}

func changeNo(x int) {
	str := ""
	for x > 0 {
		str = string(rune(x%10+'0')) + str
		x /= 10
	}

	for _, v := range str {
		z01.PrintRune(v)
	}
}
