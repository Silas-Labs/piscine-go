package piscine

func Abort(a, b, c, d, e int) int {
	sorted := []int{a, b, c, d, e}
	for x := 0; x < len(sorted); x++ {
		for y := 0; y < len(sorted)-1; y++ {
			if sorted[y] > sorted[y+1] {
				sorted[y], sorted[y+1] = sorted[y+1], sorted[y]
				sorted = append(sorted)
			}
		}
	}
	return sorted[2]
}
