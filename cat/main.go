package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args
	buff := make([]byte, 100)
	if len(args) == 1 {
		for {
			n, _ := os.Stdin.Read(buff)
			fmt.Println(string(buff[:n-1]))
		}
	}

	if len(args) >= 2 {
		for _, v := range args[1:] {
			file, error := os.Open(v)
			if error != nil {
				fmt.Println(error.Error())
			} else {
				read, _ := file.Read(buff)
				fmt.Println(string(buff[:read-1]))
			}
			file.Close()
		}
	}
}
