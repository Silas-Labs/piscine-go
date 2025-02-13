package piscine

func Join(strs []string, sep string) string {
	finalString := ""
	for _, val := range strs {
		finalString += val + sep
	}
	return finalString
}
