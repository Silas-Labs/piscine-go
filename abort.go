package piscine

func Abort(a, b, c, d, e int) int {
	sorted := []int{a, b, c, d, e}
	for x := 0; x < len(sorted); x++ {
		for y := 0; y < len(sorted); y++ {
			if sorted[x] > sorted[y] {
				sorted[x], sorted[y] = sorted[y], sorted[x]
			}
		}
	}
	return sorted[len(sorted)/2+1]
}
