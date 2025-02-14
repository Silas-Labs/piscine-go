package piscine

func MakeRange(min, max int) []int {
	var finalSlice []int
	if min >= max {
		sliceRange := []int(nil)
		return sliceRange
	} else {
		sliceRange := make([]int, max-min)
		for x := min; x <= max-1; x++ {
			sliceRange[x-min] = x
		}
		finalSlice = sliceRange
	}
	return finalSlice
}
