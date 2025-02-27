package piscine

func Compare(a, b string) int {
	size := 0
	if a == b {
		size = 0
	} else if a > b {
		size = 1
	} else {
		size = -1
	}
	return size
}
