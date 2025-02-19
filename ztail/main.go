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
		if err != nil {
			fmt.Println(err.Error())
			errCount += 1

		} else {
			fmt.Printf("==> %v <==\n", v)
			stat, _ := file.Stat()
			//fmt.Println("Filesize: ",stat.Size())
			buff := make([]byte, stat.Size())
			out, _ := file.Read(buff)
			for x := out - length; x < out; x++ {
				fmt.Print(string(buff[x]))
			}
		}
		file.Close()
	}
	if errCount >= 1 {
		os.Exit(1)
	}
}
