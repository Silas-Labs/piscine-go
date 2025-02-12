package piscine

func IsPrintable(s string) bool {
	is_printable := false
	for _, value := range s {
		if value >= 0 && value <= 31 {
			is_printable = false
			break;
		} else {
			is_printable = true	
		}
	}
	return is_printable
}
