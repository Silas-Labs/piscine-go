package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	for _, v := range args {
		if v == "galaxy" || v == "01" || v == "galaxy 01" {
			fmt.Println("Alert!!!")
		} else {
			return
		}
	}
}
