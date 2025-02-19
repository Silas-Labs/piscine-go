package piscine

func ForEach(f func(int), a []int) {
	for _, v := range a {
		f(v)
	}
}

func PrintNbr(a int) int {
	return a
}
