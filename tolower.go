package piscine

func ToLower(s string) string {
	lower := ""
	for _, value := range s {
		if value >= 65 && value <= 90 {
			lower += string(value + 32)
		} else {
			lower += string(value)
		}
	}
	return string(lower)
}
