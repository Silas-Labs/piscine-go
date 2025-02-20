package piscine

func DescendAppendRange(max, min int) []int {
	ranges := []int{}
	if min >= max {
		ranges = []int(nil)
		return ranges
	}
	for x := max; x > min; x-- {
		ranges = append(ranges, x)
	}
	return ranges
}
