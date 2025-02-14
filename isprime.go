package piscine

func IsPrime(nb int) bool {
	var result bool
	if nb <= 1 {
		return false
	}
	if nb == 2 {
		return true
	}

	for x := 2; x < nb; x++ {
		if (nb % x) == 0 {
			result = false
			break
		} else {
			result = true
		}
	}

	return result
}
