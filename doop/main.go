package main

import "os"

const (
	maxInt64 = 9223372036854775807
	minInt64 = -9223372036854775808
)

func main() {
	args := os.Args[1:]
	result, err := getMath(args)
	if len(err) > 0 {
		er := []byte(err)
		os.Stdout.Write(er)
		return
	}
	num, negative := Itoa(result)
	newString := ""
	if negative {
		newString = "-" + newString
	}
	resu := newString + num
	os.Stdout.WriteString(resu)
}

func Atoi(num string) (int, bool) {
	var val int
	var isNegative bool
	// Handle negative numbers
	if num[0] == '-' {
		isNegative = true
		num = num[1:]
	}
	for index := range num {
		if int(num[index]) < 48 || int(num[index]) > 57 {
			return 0, false
		}
		val = val*10 + int(num[index]-'0')
	}
	if isNegative {
		val = -val
	}
	return val, true
}

func getMath(args []string) (int, string) {
	if len(args) == 0 {
		return -1, ""
	}
	result := 0
	err := ""
	op := args[1]
	value1, err1 := Atoi(args[0])
	value2, err2 := Atoi(args[2])
	if !err1 || !err2 {
		return -1, ""
	}
	if op == "+" {
		if value1+value2 < maxInt64 || value1+value2 > minInt64 {
			return -1, ""
		} else {
			result = value1 + value2
		}
	} else if op == "-" {
		if value1 < maxInt64+value2 || value1 < minInt64+value2 {
			return -1, ""
		} else {
			result = value1 - value2
		}
	} else if op == "*" {
		if value2 > maxInt64/value1 || value2 < minInt64/value1 {
			return -1, ""
		} else {
			result = value1 * value2
		}
	} else if op == "/" {
		if value2 == 0 {
			err = "No division by 0"
		} else if value2 > maxInt64/value1 && value2 < minInt64/value1 {
			return -1, ""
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
	return result, err
}

func Itoa(a int) (string, bool) {
	isNegative := false
	if a < 0 {
		isNegative = true
	}
	if a == 0 {
		return "0", true
	}
	res := []rune{}
	for a > 0 {
		rem := rune((a % 10) + '0')
		res = append(res, rem)
		a /= 10
	}
	resString := ""
	for _, v := range res {
		resString = string(v) + resString
	}
	return resString, isNegative
}
