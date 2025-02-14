package piscine

func Swap(a *int, b *int) {
	y := *a
	z := *b
	*b = y
	*a = z
}
