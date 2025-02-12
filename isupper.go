package piscine

func IsUpper(s string) bool {
	is_caps := false
	for _, value := range s {
		if value >= 68 && value <= 95 {
			is_caps = true
		} else {
			break
		}
	}
	return is_caps
}
