package piscine

// /import "github.com/01-edu/z01"

func AlphaCount(s string) int {
	count := 0
	for a := 0; a <= len(s)-1; a++ {
		if int(s[a]) >= 65 && int(s[a]) >= 90 || int(s[a]) >= 97 && int(s[a]) >= 122 {
			count++
		}
	}
	return count
}
