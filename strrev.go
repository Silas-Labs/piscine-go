package piscine

func StrRev(s string) string {
	var reverse string
	for _, ch := range s {
		reverse = string(ch) + reverse
	}
	return reverse
}
