package piscine

func Join(strs []string, sep string) string {
	finalString := ""
	for index, val := range strs {
		finalString += val
		if index < len(strs)-1 {
			finalString += sep
		}
	}
	return finalString
}
