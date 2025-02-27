package piscine

func Compact(ptr *[]string) int {
	sliced := []string{}
	count := 0
	for _, v := range *ptr {
		if v != "" {
			count++
			sliced = append(sliced, v)
		}
	}
	*ptr = sliced
	return count
}
