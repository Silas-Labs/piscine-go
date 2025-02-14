package piscine

func FindNextPrime(nb int) int {
	var result int
	var is_nb_prime bool = false
	if nb <= 2 {
		return 2
	} else {
		// check if nb is prime, from 3 to nb
		for x := 2; x < nb; x++ {
			if (nb % x) == 0 {
				for y := nb + 1; ; y++ {
					is_nb_prime = true
					for z := 2; z*z <= y; z++ {
						if y%z == 0 {
							is_nb_prime = false
							break
						}
					}
					if is_nb_prime {
						result = y
						break
					}
				}
				break
			}
		}
		if result == 0 {
			result = nb
		}
	}
	return result
}
