package piscine

func BasicAtoi(s string) int {
	var n int
	for _, val := range s {
		n = n*10 + int(val-'0')
	}

	return n
}
