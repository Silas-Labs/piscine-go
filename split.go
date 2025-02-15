package piscine

func Split(s, sep string) []string {
	nextWord := ""
	sepChar := []string{}
	newString := []string{}

	for _, value := range sep {
		sepChar = append(sepChar, string(value))
	}
	for indexA, value := range s {
		for indexB, sep := range sepChar {
			nextWord += string(value)
			if s[indexA+indexB] == sepChar[indexB] {
				newString = append(newString, nextWord)
				nextWord = ""
			} else {
				nextWord += string(value)
			}
		}
	}
	newString = append(newString, nextWord)
	return newString
}
