package piscine

func Map(f func(int) bool, a []int) []bool {
	val := make([]bool, len(a))
	for index, v := range a {
		val[index] = f(v)
	}
	return val
}
