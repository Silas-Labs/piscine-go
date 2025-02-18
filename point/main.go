package main

import (
	"fmt"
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
	points := &point{}
	setPoint(points)
	fmt.Printf("x = %d, y = %d\n", points.x, points.y)
}
