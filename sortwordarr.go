package piscine

func SortWordArr(a []string) {
	for i := range a {
		for x := 0; x < len(a)-1-i; x++ {
			if a[x] > a[x+1] {
				a[x], a[x+1] = a[x+1], a[x]
			}
		}
	}
}
