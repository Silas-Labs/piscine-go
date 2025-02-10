package piscine

func IterativePower(nb int, power int) int {
	var result int = 1

	if power < 0 {
		return 0
	} else {
		if power == 0 {
			return 1
		} else {
			for x := 1; x <= power; x++ {
				result *= nb
			}
		}
	}

	return result
}
