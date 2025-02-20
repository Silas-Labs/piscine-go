package piscine

func ReverseMenuIndex(menu []string) []string {
	reverse := make([]string, len(menu))
	for x := 0; x < len(menu); x++ {
		reverse[x] = menu[len(menu)-1-x]
	}
	return reverse
}
