package piscine

func StringToIntSlice(str string) []int {
	sliced := []int{}

	if len(str) == 0 {
		sliced = nil
	} else {
		for _, v := range str {
			sliced = append(sliced, int(v))
		}
	}
	return sliced
}
