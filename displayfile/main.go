package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args
	if len(args) == 1 {
		fmt.Println("File name missing")
		return
	}
	if len(args) >= 3 {
		fmt.Println("Too many arguments")
		return
	}
	file, err := os.Open(args[1])
	fileContent := make([]byte, 15)

	if err != nil {
		fmt.Println(err.Error())
	} else {
		file.Read(fileContent)
		fmt.Print(string(fileContent))
	}
	file.Close()
}
