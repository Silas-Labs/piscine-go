package piscine

func Map(f func(int) bool, a []int) []bool {
	val := make([]bool, len(a))
	for _, v := range a {
		val = append(val, f(v))
	}
	return val
}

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
			return result
		} else {
			result = true
		}
	}
	return result
}
