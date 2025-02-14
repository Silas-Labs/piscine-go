package piscine

func AppendRange(min, max int) []int {
        ranges := []int{}

        for x := min + 1; x < max; x++ {
            ranges = append(ranges, x)
        }
        return ranges
}
