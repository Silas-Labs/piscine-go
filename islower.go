package piscine

func IsLower(s string) bool {
	is_caps := false
	for _, value := range s {
		if value >= 97 && value <= 122 {
			is_caps = true
		} else {
			is_caps = false
			break
		}
	}
	return is_caps
}
