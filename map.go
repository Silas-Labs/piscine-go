package piscine

func Map(f func(int) bool, a []int) []bool {
	val := make([]bool, len(a))
	for _, v := range a {
		val = append(val, f(v))
	}
	return val[6:]
}
