package main

import (
	"fmt"
	"os"
)


func main() {
	args := os.Args
	files := args[3:]
	length:=0
	for _, v := range args[2] {
		length = int(v-'0')
	}

	buff := make([]byte, 100)
	for _, v := range files {
		
		file,err := os.Open(v)

		if err != nil{
			fmt.Println(err.Error()) 
			
		}else{
			fmt.Printf("==> %v <==\n",v)
			out,_:=file.Read(buff)
			for x:=out-length; x<out;x++{
				fmt.Print(string(buff[x]))
			}
		}
	}
}