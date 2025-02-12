package piscine

func Index(s string, toFind string) int {
	position := 0
	if len(toFind) > 0 {
		for x := 0; x < len(s); x++ {
			if toFind[0] == s[x] && toFind[1] == s[x+1] {
				position = x
			} else {
				position = -1
			}
		}
	}
	return position
}
