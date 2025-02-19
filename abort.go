package piscine

func Abort(a, b, c, d, e int) int {
	sorted := []int{}
	if a <= b && a <= c && a <= d && a <= e {
		sorted = append(sorted, a)
	} else if b <= a && b <= c && b <= d && b <= e {
		sorted = append(sorted, b)
	} else if c <= a && c <= b && c <= d && c <= e {
		sorted = append(sorted, c)
	} else if d <= a && d <= b && d <= c && d <= e {
		sorted = append(sorted, d)
	} else if e <= a && e <= b && e <= c && e <= d {
		sorted = append(sorted, e)
	}

	return sorted[(len(sorted)/2)+1]
}
