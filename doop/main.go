package main

import "os"

const (
	MaxInt = 1<<63 - 1
	MinInt = -1 << 63
)

func main() {
	Doop()
}

func Doop() {
	arguments := os.Args[1:]
	if !Arguments(arguments) {
		return
	}
	results := Calculation(arguments)
	if results == MinInt {
		return
	}
	os.Stdout.Write(ToByte(Itoa(results) + "\n"))
}

func validOp(str string) bool {
	return str == "+" || str == "-" || str == "*" || str == "/" || str == "%"
}

func ToByte(str string) []byte {
	changeToByte := []byte(str)
	return changeToByte
}

func Itoa(results int) string {
	res := []rune{}
	if results == 0 {
		return "0"
	}
	isNegative := false
	if results < 0 {
		isNegative = true
	}
	if isNegative {
		results *= -1
	}
	for results > 0 {
		remainder := rune((results % 10) + '0')
		res = append(res, remainder)
		results /= 10
	}
	if isNegative {
		res = append(res, '-')
	}
	var resString string
	for i := len(res) - 1; i >= 0; i-- {
		resString += string(res[i])
	}
	return resString
}

func Arguments(arguments []string) bool {
	if len(arguments) != 3 {
		return false
	}
	_, isValid1 := validCheck(arguments[0])
	validOps := validOp(arguments[1])
	_, isValid2 := validCheck(arguments[2])
	return isValid1 && validOps && isValid2
}

func validCheck(s string) (int, bool) {
	aRune := []rune(s)
	num := 0
	isNegative := aRune[0] == '-'
	if isNegative {
		aRune = aRune[1:]
	}
	for _, r := range aRune {
		if r < '0' || r > '9' {
			return MinInt, false
		}
		num = num*10 + int(r) - '0'
		if num > MaxInt {
			return MinInt, false
		}
	}
	if num < 0 {
		return MinInt, false
	}
	if isNegative {
		num *= -1
	}
	return num, true
}

func Calculation(arguments []string) int {
	ops := arguments[1]
	value1, valid1 := validCheck(arguments[0])
	value2, valid2 := validCheck(arguments[2])
	if !valid1 || !valid2 {
		return MinInt
	}
	switch ops {
	case "+":
		if value1 > 0 && value2 > MaxInt-value1 || value1 < 0 && value2 < MinInt-value1 {
			return MinInt
		}
		return value1 + value2
	case "-":
		if value1 > 0 && value2 < MinInt+value1 || value1 < 0 && value2 > MaxInt+value1 {
			return MinInt
		}
		return value1 - value2
	case "*":
		if value1 > 0 && value2 > MaxInt/value1 || value2 > 0 && value1 > MaxInt/value2 || value1 < 0 && value2 < MinInt/value1 || value2 < 0 && value1 < MinInt/value2 {
			return MinInt
		}
		return value1 * value2
	case "%":
		if value2 == 0 {
			os.Stdout.Write(ToByte("No modulo by 0\n"))
			return MinInt
		}
		return value1 % value2
	case "/":
		if value2 == 0 {
			os.Stdout.Write(ToByte("No division by 0\n"))
			return MinInt
		}
		return value1 / value2
	default:
		return MinInt
	}
}
