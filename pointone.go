package main

import "fmt"

func PointOne(n *int) {
	*n = 1
	fmt.Println(*n)
}

func main() {
	n:=0
	PointOne(&n)
}
