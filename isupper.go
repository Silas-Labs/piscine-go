package piscine

func IsUpper(s string) bool {
	is_caps := false
	for _, value := range s {
		if value >= 65 && value <= 90 {
			is_caps = true
		} else if value >= 97 && value <= 122 {
			is_caps = false
			break
		} else {
			continue
		}
	}
	return is_caps
}
