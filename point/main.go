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
	output := "x = " + string(rune(x/10+'0')) + string(rune(x%10+'0')) + " y = " + string(rune(y/10+'0')) + string(rune(y%10+'0'))
	for _, v := range output {
		z01.PrintRune(v)
	}
	z01.PrintRune('\n')
}
