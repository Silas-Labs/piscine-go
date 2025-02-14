package piscine

func IsNumeric(s string) bool {
	is_numeric := false
	for _, value := range s {
		if value >= 48 && value <= 57 {
			is_numeric = true
		} else {
			is_numeric = false
			break
		}
	}
	return is_numeric
}
