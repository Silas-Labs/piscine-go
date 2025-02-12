package piscine

func IsUpper(s string) bool {
	is_caps := false
	for _, value := range s {
		if value >= 65 && value <= 90 {
			is_caps = true
		} else {
			is_caps = false
			break
		}
	}
	return is_caps
}
