package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	sorted := false
	for x := 0; x < len(a)-1; x++ {
		res := f(a[x], a[x+1])
		if res > 0 {
			sorted = false
			break
		} else {
			sorted = true
		}
	}
	return sorted
}
