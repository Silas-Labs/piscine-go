package piscine

func Sqrt(nb int) int {
	var result int = 0
	if nb < 1 {
		return 0
	} else {
		for x := 2; x <= nb; x++ {
			var square = x * x
			if square == nb {
				result = x
				break
			} else {

				continue
			}
		}
	}
	return result
}
