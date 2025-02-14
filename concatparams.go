package piscine

func ConcatParams(args []string) string {
	stringF := ""
	for x := 0; x < len(args); x++ {
		stringF += args[x] + "\n"
	}
	return stringF
}
