package piscine

func ConcatParams(args []string) string {
	stringF := ""
	for x := 0; x < len(args); x++ {
		if x == len(args)-1 {
			stringF += args[x]
		} else {
			stringF += args[x] + "\n"
		}
	}
	return stringF
}
