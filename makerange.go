package piscine

func MakeRange(min, max int) []int {
	sliceRange := make([]int, max-min-1)

	for x := 0; x < len(sliceRange); x++ {
		sliceRange[x] = min + x
	}

	return sliceRange
}
