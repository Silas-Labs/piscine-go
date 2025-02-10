package piscine

func IterativeFactorial(nb int) int {
	var factorial int = 1

	if nb < 0 || nb > 20 {
		return 0
	} else {
		for x := 1; x <= nb; x++ {
			factorial *= x
		}
	}
	return factorial
}
