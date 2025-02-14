package piscine

func AppendRange(min, max int) []int {
        ranges := []int{}
        if min >= max {
                return
        }
        for x := min ; x < max; x++ {
                ranges = append(ranges, x)
        }
        return ranges
}
