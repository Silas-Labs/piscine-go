package piscine

func intToString(s string) string {
	valid := ""
	result := ""
	for _, value := range s {
		if value == 45 && len(valid) == 0 {
			valid += "-"
		} else {
			if value == 48 {
				if len(valid) == 1 && valid[0] == '-' {
					continue
				}
			} else {
				if value >= 48 && value <= 57 {
					valid += string(value)
				}
			}
		}
	}
	if valid != "" {
		result = valid
	} else {
		result = "0"
	}
	return result
}

func TrimAtoi(s string) int {
	number := intToString(s)
	num := 0
	sign := 1
	if number[0] == '-' {
		sign = -1
		number = number[1:]
	}
	for index, _ := range number {
		num = num*10 + int(number[index]-'0')
	}

	return num * sign
}
