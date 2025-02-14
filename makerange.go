package piscine

func MakeRange(min, max int) []int {
	sliceRange := make([]int, max-min)
	if min >= max {
		sliceRange = []int(nil)
		return sliceRange
	}
	for x := min; x <= max-1; x++ {
		sliceRange[x-min] = x
	}
	return sliceRange
}
