package piscine

func Any(f func(string) bool, a []string) bool {
	var is_numeric bool = true
	for _, v := range a {
		is_numeric = f(v)
	}
	return is_numeric
}
