package piscine

func AppendRange(min, max int) []int {
	ranges := []int{}
	if min >= max {
		ranges = []int(nil)
		return ranges
	}
	for x := min; x < max; x++ {
		ranges = append(ranges, x)
	}
	return ranges
}
