package piscine

func Index(s string, toFind string) int {
	position := 0
	if len(toFind) > 0 {
		first_char := string(toFind[0])
		for x := 0; x <= len(s)-1; x++ {
			if string(s[x]) == first_char {
				position = x
				break
			} else {
				position = -1
			}
		}
	}
	return position
}
