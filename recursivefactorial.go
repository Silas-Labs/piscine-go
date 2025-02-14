package piscine

func RecursiveFactorial(nb int) int {
	var result int = 1
	if nb < 0 || nb > 20 {
		return 0
	} else {
		if nb == 0 || nb == 1 {
			result *= 1
		} else {
			result = nb * RecursiveFactorial(nb-1)
		}
	}
	return result
}
