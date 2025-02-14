package piscine

func BasicJoin(elems []string) string {
	finalString := ""
	for _, val := range elems {
		finalString += val
	}
	return finalString
}
