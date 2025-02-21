package main

import "os"

const (
	maxInt64 = 9223372036854775807
	minInt64 = -9223372036854775808
)

func main() {
	result := 0
	err := ""
	value1 := 0
	value2 := 0
	args := os.Args[1:]
	op := args[1]
	value1 = Atoi(args[0])
	value2 = Atoi(args[2])
	if op == "+" {
		if value1 > maxInt64-value2 || value1 < minInt64-value2 {
			return
		} else {
			result = value1 + value2
		}
	} else if op == "-" {
		if value1 > maxInt64+value2 || value1 < minInt64+value2 {
			return
		} else {
			result = value1 - value2
		}
	} else if op == "*" {
		if value2 > maxInt64/value1 || value2 < minInt64/value1 {
			return
		} else {
			result = value1 * value2
		}
	} else if op == "/" {
		if value2 == 0 {
			err = "No modulo by 0"
		} else {
			result = value1 / value2
		}
	} else if op == "%" {
		if value2 == 0 {
			err = "No modulo by 0"
		} else {
			result = value1 % value2
		}
	}
	if len(err) > 0 {
		println(err)
	}
	if result <= maxInt64 && result >= minInt64 {
		println(result)
	} else {
		return
	}
}

func Atoi(num string) int {
	var val int
	var isNegative bool
	// Handle negative numbers
	if num[0] == '-' {
		isNegative = true
		num = num[1:]
	}
	for index := range num {
		if int(num[index]) < 48 || int(num[index]) > 57 {
			break
		}
		val = val*10 + int(num[index]-'0')
	}
	if isNegative {
		val = -val
	}
	return val
}
