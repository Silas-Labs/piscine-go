package piscine

func IterativeFactorial(nb int) int {
	var factorial int = 1

	for x := 1; x <= nb; x++ {
		factorial *= x
	}
	return factorial
}
