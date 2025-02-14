package piscine

func IsAlpha(s string) bool {
	is_alpha := false
	for _, value := range s {
		if value >= 97 && value <= 122 || value >= 65 && value <= 90 || value >= 48 && value <= 57 {
			is_alpha = true
		} else {
			is_alpha = false
			break
		}
	}
	return is_alpha
}
