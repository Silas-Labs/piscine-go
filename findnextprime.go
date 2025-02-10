package piscine

func FindNextPrime(nb int) int {
	var result int
	if nb <= 2 {
		return 2
	} else {
		if IsPrime(nb) {
			return nb
		} else {
			for x := nb + 1; x > 1; x++ {
				if IsPrime(x) {
					result = x
					break
				}
			}
		}
	}
	return result
}
