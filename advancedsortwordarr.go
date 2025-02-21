package piscine

func AdvancedSortWordArr(a []string, f func(a, b string) int) {
		for i := range a {
				for x := 0; x < len(a)-i-1; x++ {
						if f(a[x], a[x+1]) >= 0 {
											a[x], a[x+1] = a[x+1], a[x]
						}
				}
		}
}
