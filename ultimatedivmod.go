package piscine

func UltimateDivMod(a *int, b *int) {
	y := *a
	z := *b
	*a = y / *b
	*b = y % *b
}
