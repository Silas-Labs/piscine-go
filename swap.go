package piscine

func Swap(a *int, b *int) {
	y := *a

	*b = *a
	*a = y

}
