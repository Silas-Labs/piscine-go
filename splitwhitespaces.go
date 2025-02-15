package main

import (
	"fmt"
)

func SplitWhiteSpaces(s string) []string {
	str := []string{}
	newStr := ""
	for _, v := range s {
		if v == 10 || v == 32 || v == 9 {
			if newStr != "" {
				str = append(str, newStr)
				newStr = ""
			}
		} else {
			newStr += string(v)
		}
	}
	if newStr != "" {
		str = append(str, newStr)
	}
	return str
}
