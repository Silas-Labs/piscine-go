package piscine

func MakeRange(min, max int) []int {
	sliceRange := make([]int,max-min-1)

	for x:= 0 ; x<max-1; x++ {
		sliceRange[x] = min + x
	}
	return sliceRange
}
