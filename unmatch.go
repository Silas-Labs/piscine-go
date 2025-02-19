package piscine

func Unmatch(a []int) int {
	count := 0
	for x := 0; x < len(a); x++ {
		for y := 0; y < len(a); y++ {
			if a[x] == a[y] {
				count++
			}
		}
		if count%2 != 0 {
			count = a[x]
			return count
		}
	}
	return count
}
