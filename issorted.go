package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	size := 0
	for i := range a {
		size = i + 1
	}
	up := true
	down := true
	for i := 1; i < size; i++ {
		if !(f(a[i-1], a[i]) >= 0) {
			up = false
		}
	}
	for i := 1; i < size; i++ {
		if !(f(a[i-1], a[i]) <= 0) {
			down = false
		}
	}
	return up || down
}
