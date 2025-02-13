package piscine

func Join(strs []string, sep string) string {
	finalString := ""
	for index, val := range strs {
		if index == len(strs) {
			finalString += val
		} else {
			finalString += val + sep
		}
	}
	return finalString
}
