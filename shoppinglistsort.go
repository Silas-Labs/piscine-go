package piscine

func ShoppingListSort(slice []string) []string {
	for i, _ := range slice {
		for x := 0; x < len(slice)-1-i; x++ {
			if len(slice[x]) > len(slice[x+1]) {
				slice[x], slice[x+1] = slice[x+1], slice[x]
			}
		}
	}
	return slice
}
