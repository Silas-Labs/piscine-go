package piscine

func Capitalize(s string) string {
	runes := []rune(s)
	newStr := true
	for i := 0; i < len(runes); i++ {
		if runes[i] >= 'a' && runes[i] <= 'z' || runes[i] >= 'A' && runes[i] <= 'Z' || runes[i] >= '0' && runes[i] <= '9' {
			if newStr && runes[i] >= 'a' && runes[i] <= 'z' {
				runes[i] -= 32
			} else if !newStr && runes[i] >= 'A' && runes[i] <= 'Z' {
				runes[i] += 32
			}
			newStr = false
		} else {
			newStr = true
		}
	}
	return string(runes)
}
