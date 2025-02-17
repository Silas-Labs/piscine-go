package main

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
	print("x = ", points.x, ", y = ", points.y)
}
