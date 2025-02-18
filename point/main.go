package main

type ptr struct {
	x int
	y int
}

func setPoint(val *ptr) {
	val.x = 42
	val.y = 21
	print("x = ", val.x, ", y = ", val.y, "\n")
}

func main() {
	points := &ptr{}
	setPoint(points)
}
