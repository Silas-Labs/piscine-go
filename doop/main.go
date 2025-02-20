package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args

	if len(args) == 1 {
		return
	}

	if len(args) >= 2 {
		num1, isNum := getNum(args[1])
		op := args[2]
		num2, isNum2 := getNum(args[3])

		if !isNum || !isNum2 {
			return
		}

		if op == "+" {
			fmt.Println(num1 + num2)
		} else if op == "-" {
			fmt.Println(num1 - num2)
		} else if op == "*" {
			fmt.Println(num1 * num2)
		} else if op == "%" {
			if num2 == 0 {
				fmt.Println("No modulo by 0")
			} else {
				fmt.Println(num1 % num2)
			}
		} else if op == "/" {
			if num2 == 0 {
				fmt.Println("No modulo by 0")
			} else {
				fmt.Println(num1 / num2)
			}
		} else {
			fmt.Println()
		}
	}
}

func getNum(s string) (int, bool) {
	num := 0
	for _, v := range s {
		if v >= 48 && v <= 57 {
			num = int(v - '0')
			return num, true
		} else {
			return -1, false
		}
	}
	return num, false
}
