package piscine

func ActiveBits(n int) int {
	mod := []int{}
	count := 0
	for n != 0 {
		val := n % 2
		mod = append(mod, val)
		n /= 2
	}
	for _, val := range mod {
		if val == 1 {
			count++
		}
	}
	return count
}
