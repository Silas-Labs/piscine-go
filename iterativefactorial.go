package piscine

func IterativeFactorial(nb int) int {
	var factorial int = 1

	if nb < 0 {
		factorial = 0
	} else {
		if nb >= 0 && nb <= 1 {
			factorial *= 1
		} else {
			for x := nb; x >= 1; x-- {
				factorial *= x
			}
		}
	}
	if factorial < 0 {
		factorial = 0
	}
	return factorial
}
