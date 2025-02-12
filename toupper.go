package piscine

func ToUpper(s string) string {
	caps := ""
	for _, value := range s {
		if value >= 97 && value <= 122 {
			caps += string(value - 32)
		} else {
			caps += string(value)
		}
	}
	return string(caps)
}
