package piscine

func Max(a []int) int {
	if len(a) == 0 {
		return 0
	}
	max := 0
	for x := 0; x < len(a); x++ {
		for y := 0; y < len(a); y++ {
			if a[x] > a[y] {
				if a[x] > max {
					max = a[x]
				}
			}
		}
	}
	return max
}
