package main

import (
	"fmt"
	"os"
)

func main() {
	errCount := 0
	args := os.Args
	files := args[3:]
	length := 0
	for _, v := range args[2] {
		length = int(v - '0')
	}
	for _, v := range files {
		file, err := os.Open(v)
		file.Seek(int64(length), 0)
		defer file.Close()
		if err != nil {
			fmt.Println(err.Error())
			errCount++
		} else {
			fmt.Printf("==> %v <==\n", v)
			buff := make([]byte, int64(length))
			_, err := file.Read(buff)
			if err != nil {
				fmt.Println(err.Error())
				errCount++
			} else {
				fmt.Println(string(buff))
			}
		}
	}
	if errCount >= 1 {
		os.Exit(1)
	}
}
