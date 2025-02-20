package piscine

func LoafOfBread(str string) string {
	if len(str) < 5 {
		return "Invalid Output\n"
	}

	if len(str) == 0 {
		return "\n"
	}
	res := ""
	wordCount := 0
	result := []string{}
	skip := false
	for _, char := range str {
		if skip {
			skip = false
			continue
		}
		if char != ' ' {
			res += string(char)
			wordCount++
		} else {
			continue
		}
		if wordCount == 5 {
			result = append(result, res)
			res = ""
			wordCount = 0
			skip = true
		}
	}
	if res != "" {
		result = append(result, res)
	}
	words := ""
	for i, str := range result {
		if i != len(result)-1 {
			words = words + str + " "
		} else {
			words = words + str
		}
	}
	return words + "\n"
}
